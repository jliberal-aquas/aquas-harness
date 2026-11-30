package adapter

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"aquas-tools/tools/internal/closing"
)

// stopInput son los campos de Stop y SubagentStop que el adaptador usa
// (https://code.claude.com/docs/en/hooks).
type stopInput struct {
	TranscriptPath       string `json:"transcript_path"`
	AgentTranscriptPath  string `json:"agent_transcript_path"`
	StopHookActive       bool   `json:"stop_hook_active"`
	LastAssistantMessage string `json:"last_assistant_message"`
}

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

// readClaudeCode lee el JSON de Stop o SubagentStop. El texto final sale de
// last_assistant_message porque el transcript puede ir rezagado; si ese texto no
// nombra un result, el subagente entregó su informe con SubagentHandback y el texto
// final es el message de esa llamada. El transcript también aporta las llamadas a herramientas.
func readClaudeCode(ctx context.Context, r io.Reader) (closing.Input, error) {
	var s stopInput
	if err := json.NewDecoder(r).Decode(&s); err != nil {
		return closing.Input{}, fmt.Errorf("la entrada de Claude Code no es un JSON legible: %w", err)
	}
	in := closing.Input{Message: s.LastAssistantMessage, Retry: s.StopHookActive}
	tp := s.AgentTranscriptPath
	if tp == "" {
		tp = s.TranscriptPath
	}
	if tp == "" {
		return in, nil
	}
	calls, handback, err := readTranscript(ctx, tp)
	if err != nil {
		return closing.Input{}, err
	}
	in.Calls = calls
	if handback != "" && !strings.Contains(in.Message, "result.json") {
		in.Message = handback
	}
	return in, nil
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

// writeClaudeCode escribe {decision: block, reason} con cada problema, o nada si no hay.
func writeClaudeCode(w io.Writer, v closing.Verdict) error {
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
