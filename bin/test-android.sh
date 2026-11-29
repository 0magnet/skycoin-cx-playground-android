#!/bin/sh
# test-android.sh runs the emulator tests of tests/ on the Android rig, the
# headless emulator in the docker image of docker/emulator, through
# cmd/emulator-driver. The micro agent test there is
# femtoclaw-replay-in-emulator, the femtoclaw port replayed in the app. It
# needs docker and /dev/kvm, and says so and stops when either is missing.
set -u
root=$(cd "$(dirname "$0")/.." && pwd)
image=${RIG_IMAGE:-cx-android-rig}
command -v docker > /dev/null || { echo "SKIP android: docker is not installed, the emulator cannot boot here"; exit 1; }
[ -r /dev/kvm ] && [ -w /dev/kvm ] || { echo "SKIP android: /dev/kvm is not usable, the emulator cannot boot here"; exit 1; }
cd "$root"
docker image inspect "$image" > /dev/null 2>&1 || docker build -t "$image" docker/emulator || exit 1
exec go run ./cmd/emulator-driver suite -boot -stop -image "$image" "$@"
