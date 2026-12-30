---
name: build-rg477v
description: Build, sign, verify and optionally install this controller-enabled Go/Fyne app on the Anbernic RG477V. Use for release tooling or Android delivery changes.
---

# Build for the RG477V

Work from the repo root. **Build only by default.** Never infer permission to install, launch, register a shortcut or replace an existing signing identity. Read [app.id](../../../app.id) and [app.name](../../../app.name); do not use the template identity. Use a fresh increasing integer version code per distributed build, independent of its human-readable version.

## Host

Use Linux, Go, Task and [desktop prerequisites](../../../agents/testing.md#desktop-setup), Fyne CLI 1.7.5, JDK 17, SDK platform 35/build-tools 35.0.1, NDK 27.2.12479018, bundletool 1.18.3 as an executable, OpenSSL, patch, zip and unzip. Set `JAVA_HOME`, `ANDROID_HOME`, `ANDROID_NDK_HOME` and PATH as needed; see [defaults](../../../scripts/android-common). Device operations also need SDK platform-tools. The SDK platform installed on the host and the target in the final APK are distinct.

## Signing identity

- **Brand-new project only**: after choosing a permanent unique ID and confirming no release key already exists, run `scripts/init-signing "$(cat app.id)"` once. It creates a private PKCS12 (alias `release`) and random passphrase in `$HOME/.local/share/<app.id>/android-signing` and writes the public fingerprint to `android/release-cert.sha256`. Commit **only** the public pin. Back up the actual private directory securely offline.
- For an existing app or another checkout, restore the original directory containing `release.p12` and `passphrase`. To override its location, export an absolute `RG477V_SIGNING_DIR` outside the repo. Never print secrets, regenerate lost keys, edit the pin to bypass a mismatch or stage private files. Stop if identity or recovery is uncertain.

## Build and verify

```sh
scripts/build-rg477v 0.1.0 1
# Alternative, with the sound build tag and a fresh code:
scripts/build-rg477v --sound 0.1.1 2
```

The [builder](../../../scripts/build-rg477v) checks the key, lints, tests, probes the mobile driver, stages a temporary module and Fyne, runs `fyne release` and extracts a signed universal APK with bundletool. It checks the APK's package, label, version, pinned signer, launcher, non-debuggable status, min API 21, target 36 and arm64-v8a. Outputs are `bin/<app.id>-VERSION-CODE-arm64.{aab,apk}`. Install the APK, not the AAB. Never overwrite a released artifact.

**Staging:** only approved inputs are copied. Add new local packages and embedded assets to the builder's allowlist. Stage the runtime PNG files in [art/library](../../../art/library/) and [art/play](../../../art/play/), not the Krita sources or reference sheets. Apply `tap.patch` to the staged mobile driver and `controller.patch` then `activity.patch` inside its app package. Stage `activity.go.in`, `controller.go.in`, `controller_keys.go.in` and the shared `reports.go`, `directions.go` and `chord.go` as Android-only driver sources. Never ship the host fixtures or the virtual pad. Never edit the module cache or export a global modfile. On Fyne upgrades, review all patches and their assumptions, rerun [host checks](../../../agents/testing.md), build a newly numbered APK, then check the physical device separately with approval. A successful link does not prove input delivery.

## Install only on explicit request

1. Confirm the specific USB serial with `adb devices -l`, the intended package, artifact and whether an existing installation should be updated. Do not assume that any connected Android device is the intended handheld. For requested installs or updates on Joel’s RG477V, closing Memory Game and losing an unfinished run or its in-memory score is always approved. No extra confirmation is needed for that. Stop if other unsaved work is at risk.
   **Before updating:** Saved history is persistent user data. If a playtest is also authorized, check History before installing. Note the game, level, result count, date and score of an existing entry for comparison. Do not create a score just to test an update.
2. Run `scripts/install-rg477v SERIAL bin/<app.id>-VERSION-CODE-arm64.apk`, substituting the actual serial and path. It checks the APK, device state, ABI/API and exact package. For an update it pulls the installed base, checks signer and increasing version code, and uses `install -r`. It pulls the installed APK again to compare bytes. This helper expects one base APK, not split installs. On ambiguity or timeout inspect package state before retrying. Never uninstall, clear data, downgrade, dismiss user prompts or disable protection.
3. Optional ES-DE registration: when requested, run `scripts/register-es-de SERIAL`. Memory Game belongs in **Android Games** (`/storage/0123-4567/ROMs/androidgames`). For another mount, set `RG477V_APPS_DIR` to its `androidgames` directory. The helper verifies installation and an existing shortcut or creates `<app.name>.app` containing the ID. It never overwrites another shortcut. If a shortcut already exists in Android Apps, verify its package ID and move it to Android Games without overwriting or duplicating an entry. After adding or moving a shortcut use **Main Menu → Utilities → Rescan ROM Directory**. File verification is not visual verification. Report a registration failure separately; do not reinstall the APK.
4. Only if requested, launch and perform the [handheld checks](../../../playtests/handheld.md). Distinguish injected input from real button/axis reports. Test both rapid Home and overlapping Back/relaunch, not just a repainted frame.
   **After updating:** Before playing, compare the same History entry and count with the pre-update baseline. If results are missing or changed unexpectedly, stop and report the discrepancy without clearing data or reinstalling. If no baseline was available or launch was not authorized, report history preservation as unverified. Verifying APK bytes alone does not verify saved data.

Maintain this skill and the scripts together.
