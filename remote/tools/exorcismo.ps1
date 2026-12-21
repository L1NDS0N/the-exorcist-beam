# The Exorcist Beam - exorcismo avulso (Windows PowerShell).
# Desativa (REVERSIVEL) o malware/adware ja documentado do HY300. Nao precisa de root nem de IA.
#   uso:  .\exorcismo.ps1 [-Tudo] [-Reverter]     (ADB ja conectado: adb connect IP:PORTA)
param([switch]$Tudo, [switch]$Reverter, [string]$Adb = "adb")
$malware  = "com.adups.fota","com.android.fungo","com.android.toofifi","com.fotas.wanapp","com.xintu.systemadplayer","com.chiptrip.xapkinstall"
$vendor   = "android.rockchip.update.service","com.DeviceTest"
$optional = "com.rockchips.mediacenter","com.android.egg","com.google.android.gms","com.google.android.gsf","com.google.android.youtube.tv","com.android.chrome"

$list = $malware + $vendor
if ($Tudo -or $Reverter) { $list += $optional }
& $Adb get-state *> $null
if ($LASTEXITCODE -ne 0) { Write-Host "ADB sem aparelho. Conecte: adb connect IP:PORTA"; exit 1 }
$installed = (& $Adb shell pm list packages) -replace "`r", ""
$n = 0
foreach ($p in $list) {
  if ($installed -notcontains "package:$p") { continue }
  if ($Reverter) { Write-Host "reativando $p"; & $Adb shell pm enable $p | Out-Null }
  else { Write-Host "desativando $p"; & $Adb shell pm disable-user --user 0 $p | Out-Null; & $Adb shell am force-stop $p | Out-Null }
  $n++
}
Write-Host "Pronto: $n pacote(s). Reinicie o projetor. Para desfazer: .\exorcismo.ps1 -Reverter"
