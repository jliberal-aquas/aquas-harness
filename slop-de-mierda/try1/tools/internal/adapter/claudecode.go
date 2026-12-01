package adapter

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"aquas-tools/tools/internal/closing"
	"aquas-tools/tools/internal/guard"
)

// stopInput son los campos de Stop y SubagentStop que el adaptador usa
// (https://code.claude.com/docs/en/hooks).
type stopInput struct {
	TranscriptPath       string `json:"transcript_path"`
	AgentTranscriptPath  string `json:"agent_transcript_path"`
	StopHookActive       bool   `json:"stop_hook_active"`
	LastAssistantMessage string `json:"last_assistant_message"`
	HookEventName        string `json:"hook_event_name"`
	AgentType            string `json:"agent_type"`
	AgentID              string `json:"agent_id"`
	ToolInput            struct {
		Message string `json:"message"`
	} `json:"tool_input"`
}

// preToolUse es el evento que se dispara antes de que SubagentHandback entregue el reporte.
const preToolUse = "PreToolUse"

// transcriptLine es una línea del transcript JSONL; el contenido de un mensaje
// puede ser texto o una lista de bloques.
type transcriptLine struct {
	Message struct {
		Content json.RawMessage `json:"content"`
	} `json:"message"`
}

// block es un bloque de contenido del transcript; solo importan los tool_use.
type block struct {
	Type  string `json:"type"`
	Name  string `json:"name"`
	Input struct {
		FilePath     string `json:"file_path"`
		Path         string `json:"path"`
		NotebookPath string `json:"notebook_path"`
		Command      string `json:"command"`
		Message      string `json:"message"`
	} `json:"input"`
}

// readClaudeCode lee Stop, SubagentStop o PreToolUse sobre SubagentHandback y devuelve la entrada neutral
// y el nombre del evento.
func readClaudeCode(ctx context.Context, r io.Reader) (closing.Input, string, error) {
	var s stopInput
	if err := json.NewDecoder(r).Decode(&s); err != nil {
		return closing.Input{}, "", fmt.Errorf("la entrada de Claude Code no es un JSON legible: %w", err)
	}
	in := closing.Input{Message: s.LastAssistantMessage, Retry: s.StopHookActive, Agent: s.AgentType}
	if s.HookEventName == preToolUse {
		// el reporte ya pasó por el bloqueo de Stop si lo hubo: es un reintento
		in.Message, in.Retry = s.ToolInput.Message, true
	}
	tp := subagentTranscript(s)
	if tp == "" {
		return in, s.HookEventName, nil
	}
	calls, handback, err := readTranscript(ctx, tp)
	if err != nil {
		return closing.Input{}, "", err
	}
	in.Calls = calls
	// last_assistant_message manda porque el transcript puede ir rezagado; sin result en él, el reporte es el handback
	if s.HookEventName != preToolUse && handback != "" && !strings.Contains(in.Message, "result.json") {
		in.Message = handback
	}
	return in, s.HookEventName, nil
}

// subagentTranscript elige el transcript del subagente: agent_transcript_path si viene; si no,
// transcript_path cuando ya es agent-<id>.jsonl; si no, el derivado <transcript_path sin .jsonl>/subagents/agent-<id>.jsonl.
func subagentTranscript(s stopInput) string {
	if s.AgentTranscriptPath != "" {
		return s.AgentTranscriptPath
	}
	id := strings.TrimPrefix(s.AgentID, "agent-")
	file := "agent-" + id + ".jsonl"
	if id == "" || s.TranscriptPath == "" || strings.HasSuffix(s.TranscriptPath, "/"+file) || strings.HasSuffix(s.TranscriptPath, `\`+file) {
		return s.TranscriptPath
	}
	return strings.TrimSuffix(s.TranscriptPath, ".jsonl") + "/subagents/" + file
}

// readTranscript convierte un transcript JSONL en las llamadas a herramientas que contiene
// y en el message de la última llamada SubagentHandback (vacío si no hay).
func readTranscript(ctx context.Context, name string) ([]closing.Call, string, error) {
	f, err := os.Open(name)
	if err != nil {
		return nil, "", fmt.Errorf("leyendo el transcript: %w", err)
	}
	defer f.Close()

	var calls []closing.Call
	var handback string
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 64<<20) // una línea del transcript puede traer un archivo entero
	for sc.Scan() {
		if err := ctx.Err(); err != nil {
			return nil, "", err
		}
		if len(bytes.TrimSpace(sc.Bytes())) == 0 {
			continue
		}
		var line transcriptLine
		if err := json.Unmarshal(sc.Bytes(), &line); err != nil {
			return nil, "", fmt.Errorf("transcript con una línea que no es JSON: %w", err)
		}
		var blocks []block
		if json.Unmarshal(line.Message.Content, &blocks) != nil {
			continue // el contenido es texto plano: no hay llamadas
		}
		for _, b := range blocks {
			if b.Type != "tool_use" {
				continue
			}
			if b.Name == "SubagentHandback" {
				handback = b.Input.Message
			}
			p := b.Input.FilePath
			if p == "" {
				p = b.Input.NotebookPath
			}
			if p == "" {
				p = b.Input.Path
			}
			calls = append(calls, closing.Call{Tool: b.Name, Path: p, Command: b.Input.Command})
		}
	}
	if err := sc.Err(); err != nil {
		return nil, "", fmt.Errorf("leyendo el transcript: %w", err)
	}
	return calls, handback, nil
}

// blockOutput es la respuesta de Claude Code que mantiene al agente trabajando.
type blockOutput struct {
	Decision string `json:"decision"`
	Reason   string `json:"reason"`
}

// denyOutput es la respuesta de PreToolUse que niega la llamada a la herramienta.
type denyOutput struct {
	HookSpecificOutput struct {
		HookEventName            string `json:"hookEventName"`
		PermissionDecision       string `json:"permissionDecision"`
		PermissionDecisionReason string `json:"permissionDecisionReason"`
	} `json:"hookSpecificOutput"`
}

// writeClaudeCode escribe con cada problema {decision: block, reason} (Stop y SubagentStop)
// o, en PreToolUse, el deny con el mismo reason; sin problemas no escribe nada.
func writeClaudeCode(w io.Writer, event string, v closing.Verdict) error {
	if len(v.Problems) == 0 {
		return nil
	}
	var b strings.Builder
	b.WriteString("Chequeo de cierre: aún no puedes terminar.")
	for _, p := range v.Problems {
		b.WriteString("\n- " + p.Text)
	}
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	if event == preToolUse {
		var d denyOutput
		d.HookSpecificOutput.HookEventName = preToolUse
		d.HookSpecificOutput.PermissionDecision = "deny"
		d.HookSpecificOutput.PermissionDecisionReason = b.String()
		return enc.Encode(d)
	}
	return enc.Encode(blockOutput{Decision: "block", Reason: b.String()})
}

// promptInput es el campo de UserPromptSubmit que el adaptador usa
// (https://code.claude.com/docs/en/hooks).
type promptInput struct {
	Cwd string `json:"cwd"`
}

// readClaudeCodePrompt lee el cwd del JSON de UserPromptSubmit.
func readClaudeCodePrompt(r io.Reader) (string, error) {
	var p promptInput
	if err := json.NewDecoder(r).Decode(&p); err != nil {
		return "", fmt.Errorf("la entrada de Claude Code no es un JSON legible: %w", err)
	}
	return p.Cwd, nil
}

// writeClaudeCodePrompt escribe {decision: block, reason} con los problemas, o nada si no hay.
func writeClaudeCodePrompt(w io.Writer, problems []string) error {
	if len(problems) == 0 {
		return nil
	}
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	return enc.Encode(blockOutput{Decision: "block", Reason: strings.Join(problems, "\n")})
}

// claudeCodeFlowTools son las herramientas que Claude Code da a todo agente para su flujo
// (https://code.claude.com/docs/en/tools-reference): entregar el reporte y cargar herramientas diferidas.
var claudeCodeFlowTools = []string{"SubagentHandback", "ToolSearch"}

// toolInput son los campos de PreToolUse que el guardián usa (https://code.claude.com/docs/en/hooks).
type toolInput struct {
	AgentType string `json:"agent_type"`
	ToolName  string `json:"tool_name"`
	Cwd       string `json:"cwd"`
	ToolInput struct {
		Command      string `json:"command"`
		FilePath     string `json:"file_path"`
		Path         string `json:"path"`
		Glob         string `json:"glob"`
		SubagentType string `json:"subagent_type"`
	} `json:"tool_input"`
}

// readClaudeCodeTool lee agent_type, tool_name y los campos de tool_input que el guardián revisa.
func readClaudeCodeTool(r io.Reader) (guard.Call, error) {
	var t toolInput
	if err := json.NewDecoder(r).Decode(&t); err != nil {
		return guard.Call{}, fmt.Errorf("la entrada de Claude Code no es un JSON legible: %w", err)
	}
	p := t.ToolInput.FilePath
	if t.ToolName == "Grep" {
		// Grep sin path busca en el directorio de trabajo del hook (cwd); sin cwd el guardián usa el root
		p = cmp.Or(t.ToolInput.Path, t.Cwd)
	}
	return guard.Call{
		Role:         t.AgentType,
		Tool:         t.ToolName,
		Command:      t.ToolInput.Command,
		Path:         p,
		Glob:         t.ToolInput.Glob,
		SubagentType: t.ToolInput.SubagentType,
		Flow:         slices.Contains(claudeCodeFlowTools, t.ToolName),
	}, nil
}

// writeClaudeCodeTool escribe el deny de PreToolUse con el motivo, o nada si la llamada se permite.
func writeClaudeCodeTool(w io.Writer, d guard.Decision) error {
	if d.Allow {
		return nil
	}
	var o denyOutput
	o.HookSpecificOutput.HookEventName = preToolUse
	o.HookSpecificOutput.PermissionDecision = "deny"
	o.HookSpecificOutput.PermissionDecisionReason = d.Reason
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	return enc.Encode(o)
}
