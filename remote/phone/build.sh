#!/usr/bin/env bash
# Compila o APK emissor (espelho do celular) sem Gradle. Requer JDK 17 e Android SDK (platform 30, build-tools 34).
set -euo pipefail
cd "$(dirname "$0")"
SDK=${ANDROID_HOME:-$HOME/android-sdk}; BT=$SDK/build-tools/34.0.0; JAR=$SDK/platforms/android-30/android.jar
x() { if [ -x "$BT/$1" ]; then echo "$BT/$1"; elif [ -f "$BT/$1.bat" ]; then echo "$BT/$1.bat"; else echo "$BT/$1.exe"; fi; }
rm -rf build && mkdir -p build/classes build/dex
"$(x aapt2)" compile --dir res -o build/res.zip
"$(x aapt2)" link -o build/base.apk --manifest AndroidManifest.xml -I "$JAR" -A assets --java build/gen build/res.zip
javac -encoding UTF-8 -source 8 -target 8 -Xlint:-options -cp "$JAR" -d build/classes $(find src free build/gen -name '*.java')
"$(x d8)" --min-api 29 --output build/dex $(find build/classes -name '*.class') --lib "$JAR"
cp build/base.apk build/unsigned.apk
(cd build/dex && jar uMf ../unsigned.apk classes.dex)  # jar do JDK (sem depender de zip)
"$(x zipalign)" -f 4 build/unsigned.apk build/aligned.apk
KS=${KEYSTORE:-$HOME/.hy300-painel.jks}
[ -f "$KS" ] || keytool -genkeypair -keystore "$KS" -storepass "${KS_PASS:-hy300painel}" -keypass "${KS_PASS:-hy300painel}" -alias painel -keyalg RSA -keysize 2048 -validity 10000 -dname "CN=HY300 Painel" >/dev/null 2>&1
"$(x apksigner)" sign --ks "$KS" --ks-pass "pass:${KS_PASS:-hy300painel}" --out build/exorcist-beam-espelho.apk build/aligned.apk
ls -la build/exorcist-beam-espelho.apk
