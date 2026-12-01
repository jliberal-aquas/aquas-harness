# Exporta a Markdown las conversaciones de las sesiones principales de aquas-harness.
# El archivo fuente es solo ASCII: los acentos y emojis se arman con codigos Unicode,
# porque Windows PowerShell 5.1 lee un .ps1 sin BOM como ANSI y los rompe.

$ErrorActionPreference = 'Stop'
$root = Join-Path $env:USERPROFILE '.claude\projects'
$out  = Join-Path $PSScriptRoot 'transcript-aquas-harness.md'

$oo    = [char]0x00F3                       # o con tilde
$dot   = [char]0x00B7                       # punto medio
$human = [char]::ConvertFromUtf32(0x1F9D1)  # persona
$bot   = [char]::ConvertFromUtf32(0x1F916)  # robot

$dirs  = Get-ChildItem $root -Directory | Where-Object { $_.Name -like 'D--Sillicon-Saint-AQUAS-Projects-aquas-harness*' }
$files = foreach ($d in $dirs) { Get-ChildItem $d.FullName -Filter *.jsonl -File }

function Get-Text($content) {
    if ($null -eq $content) { return '' }
    if ($content -is [string]) { return $content }
    return (($content | Where-Object { $_.type -eq 'text' } | ForEach-Object { $_.text }) -join "`n")
}

$sessions = foreach ($f in $files) {
    $start = $null
    foreach ($line in [IO.File]::ReadLines($f.FullName)) {
        try { $o = $line | ConvertFrom-Json } catch { continue }
        if ($o.timestamp) { $start = [datetime]$o.timestamp; break }
    }
    if ($start) { [pscustomobject]@{ File = $f; Start = $start } }
}

$sb = [Text.StringBuilder]::new()
[void]$sb.AppendLine("# Transcripci${oo}n completa $dot aquas-harness")
[void]$sb.AppendLine('')
[void]$sb.AppendLine("HUMANO = tus mensajes, tal como los escribiste. CLAUDE = las respuestas de la sesi${oo}n principal. No incluye llamadas a herramientas ni trabajo interno de subagentes.")
[void]$sb.AppendLine('')

$n = 0
foreach ($s in ($sessions | Sort-Object Start)) {
    $n++
    [void]$sb.AppendLine('---')
    [void]$sb.AppendLine("# Sesi${oo}n $n $dot $($s.Start.ToString('yyyy-MM-dd HH:mm')) UTC $dot $($s.File.Name)")
    [void]$sb.AppendLine('')
    foreach ($line in [IO.File]::ReadLines($s.File.FullName)) {
        try { $o = $line | ConvertFrom-Json } catch { continue }
        if ($o.isSidechain -or $o.isMeta -or $o.isCompactSummary) { continue }
        $ts = ''
        if ($o.timestamp) { $ts = ([datetime]$o.timestamp).ToString('yyyy-MM-dd HH:mm:ss') }
        $text = Get-Text $o.message.content
        if ([string]::IsNullOrWhiteSpace($text)) { continue }
        if ($o.type -eq 'user') {
            if ($text.TrimStart().StartsWith('<')) { continue }
            [void]$sb.AppendLine("## $human HUMANO $dot $ts")
        } elseif ($o.type -eq 'assistant') {
            [void]$sb.AppendLine("## $bot CLAUDE $dot $ts")
        } else { continue }
        [void]$sb.AppendLine('')
        [void]$sb.AppendLine($text)
        [void]$sb.AppendLine('')
    }
}

[IO.File]::WriteAllText($out, $sb.ToString(), [Text.UTF8Encoding]::new($true))
Write-Host "Listo: $out ($n sesiones)"
