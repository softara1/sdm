# Run only where packaging is authorized. Builds two local comparisons; uploads nothing.
param([Parameter(Mandatory)][string]$ISCC,
      [Parameter(Mandatory)][string]$OutputDirectory)
$ErrorActionPreference='Stop'
$compiler=(Resolve-Path -LiteralPath $ISCC).Path
$root=Split-Path -Parent (Split-Path -Parent $PSScriptRoot)
$script=Join-Path $PSScriptRoot 'mdm.iss'
$manifest=Get-Content -LiteralPath (Join-Path $root 'Cargo.toml') -Raw
$version=[regex]::Match($manifest,'(?m)^version\s*=\s*"([^"\r\n]+)"').Groups[1].Value
if (!$version) { throw 'Could not read the current app version.' }
$out=[IO.Path]::GetFullPath($OutputDirectory)
if (Test-Path -LiteralPath $out) { throw 'Use a new private output directory.' }
New-Item -ItemType Directory -Path $out | Out-Null
function Compile-Variant([string]$Name,[bool]$Plain) {
 $args=@('/Qp',"/DAppVersion=$version","/O$out","/F$Name")
 if ($Plain) { $args += '/DPlainSetupArt' }
 & $compiler @args $script | Out-Host
 if ($LASTEXITCODE -ne 0) { throw "ISCC failed on $Name." }
 $file=Get-Item -LiteralPath (Join-Path $out "$Name.exe")
 [pscustomobject]@{ Name=$Name; Bytes=$file.Length; SHA256=(Get-FileHash -LiteralPath $file.FullName -Algorithm SHA256).Hash }
}
$branded=Compile-Variant 'sdm-measure-branded' $false
$plain=Compile-Variant 'sdm-measure-plain' $true
[pscustomobject]@{ AppVersion=$version; VariantSigning='both unsigned'; Branded=$branded; Plain=$plain; SavingsBytes=$branded.Bytes-$plain.Bytes; Smaller=($plain.Bytes -lt $branded.Bytes) } | ConvertTo-Json -Depth 4
