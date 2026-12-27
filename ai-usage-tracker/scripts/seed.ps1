# Versão equivalente ao seed.sh para PowerShell no Windows.
param([string]$ApiUrl = "http://localhost:8080")
$ErrorActionPreference = "Stop"
function Send-Events([string]$File, [int]$Expected) {
    $Count = 0
    Get-Content -LiteralPath (Join-Path $PSScriptRoot $File) | ForEach-Object {
        if ([string]::IsNullOrWhiteSpace($_)) { return }
        $Payload = $_
        $Status = 0
        $Content = ""
        try {
            $Response = Invoke-WebRequest -UseBasicParsing -Uri "$ApiUrl/events" -Method Post -ContentType "application/json" -Body $Payload
            $Status = [int]$Response.StatusCode
            $Content = $Response.Content
        } catch {
            if (-not $_.Exception.Response) { throw }
            $Status = [int]$_.Exception.Response.StatusCode
            $Content = $_.ErrorDetails.Message
        }
        Write-Host "HTTP $Status (esperado $Expected): $Content"
        if ($Status -ne $Expected) { throw "Falha no seed: HTTP $Status, esperado $Expected" }
        $Count++
    }
    Write-Host "$Count eventos verificados ($Expected)."
}
Send-Events "seed-valid.jsonl" 201
Send-Events "seed-invalid.jsonl" 400
