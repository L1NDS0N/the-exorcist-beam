#!/usr/bin/env bash
# Testa IrPower (funcoes puras) com javac/java contra o android.jar so para compilar.
set -euo pipefail
cd "$(dirname "$0")/.."
SDK=${ANDROID_HOME:-$HOME/android-sdk}; JAR=$SDK/platforms/android-30/android.jar
rm -rf build/test && mkdir -p build/test
javac -encoding UTF-8 -cp "$JAR" -d build/test src/io/exorcist/beam/IrPower.java test/IrPowerProbe.java test/IrPowerTest.java
java -cp build/test IrPowerTest
