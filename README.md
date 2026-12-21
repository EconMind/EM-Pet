# EM-Pet

A transparent, always-on-top Go and Ebitengine desktop companion for Windows x64 and macOS 14+ (Apple silicon and Intel). Artwork, snow, lights, the EconMind crest and the music box are embedded. There is no webview.

## Play

1. On Windows, select Extract All on EM-Pet-Windows-x64.zip, choose a folder, then run EM-Pet/EM-Pet.exe. Alternatively save the single EM-Pet-Windows-x64.exe directly. No installer, Store or administrator account is required. On macOS, unzip and drag EM-Pet.app to Applications.
2. On the EconMind profile, copy the code for an earned charm from the medal wall. Keep this reusable code private. Anyone with the code can unlock the local charm. It does not grant a medal or access to the account.
3. Click the crest or hold for half a second and choose Redeem. Paste the code and select Save. The first redemption needs a connection. The app saves the charm ID, selection and shortcuts under EM-Pet in the OS user configuration directory, without saving the code. Switch works offline.
4. Drag to move. Click the globe or press Space to start or pause the tune. Hold or right-click the pet for five shortcut slots. Click a plus to add an HTTPS URL, or right-click a slot to replace or clear it. Choose Compact to shrink the pet or Unpin to let other windows cover it. These settings persist across restarts. Empty margins allow clicks through to the desktop. Escape closes a menu or exits.

Shortcuts open in the system browser. For non-EconMind icons the app requests only the hostname from Google's favicon service and caches the result. The redemption client reads public settings from https://econmind.group/em-pet.json and calls redeem_pet_code. The server returns only a charm identifier. New charm types need a matching renderer in a client update.

## Build

From the repository root on Windows, use Go 1.26.1, Python 3.11+ and the Windows SDK SignTool for releases. Only macOS packaging needs FFmpeg. The output directory must exist. Existing packages are never overwritten.

```powershell
go mod verify
go vet ./...
go test ./...
python build.py <output-directory> <build-cache-directory> win
```

Omit the final win argument to build both platforms, or use mac for macOS alone. The ZIP and standalone EXE are identical builds. A preview build is unsigned and may be blocked by system policy. Never disable OS protections to run it. Publish preview builds only on a clearly labeled prerelease, without changing the stable updater. The script runs the Windows executable with --check to verify embedded media. Run node melody.mjs only to regenerate the tune. These are local test builds. Sign the Windows executable with an organization-approved, publicly trusted Authenticode identity and a SHA-256 timestamp. Sign and notarize macOS builds before public distribution. Test both on actual devices.

## Publish a release

Increment Version in internal/updates/update.go before building a new version. Keep the Ed25519 signing key outside Git and outside release assets. The public key in internal/updates/release.pub must match installed clients. Platform signing is separate. Keep the final signed EM-Pet-Windows-x64.exe in the output directory, and arm64 and amd64 in the build directory. When signing, recreate the Windows ZIP from the signed EXE before distributing it. The release script verifies Authenticode and checks for a timestamp before reading the update signing key. It packages the same signed Windows bytes as the updater payload. A local self-signed certificate cannot establish publisher trust on customer machines.

```powershell
# For a trusted publisher certificate in the current user's Windows certificate store.
# For managed cloud signing, sign with the provider before running release.mjs.
signtool sign /sha1 <certificate-thumbprint> /fd SHA256 /tr <timestamp-url> /td SHA256 <output-directory>\EM-Pet-Windows-x64.exe
node release.mjs <build-cache-directory> <output-directory> <private-key.pem>
```

Publish EM-Pet-Windows-x64.exe, EM-Pet-Windows-x64.zip, EM-Pet-macOS-Universal.zip and all three pairs of EM-Pet-{platform}.json and .bin files together as a stable GitHub Release in EconMind/EM-Pet. The medal wall discovers the downloads by these exact names.

The client checks the latest stable GitHub release at startup and every 12 hours. It verifies a signature binding the target OS/architecture, increasing version and SHA-256 digest, checks the downloaded bytes, and runs --check before activation. At next launch the installed launcher verifies the staged executable again. Offline failures leave the installed version and collection usable.
