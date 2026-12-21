"""Build the Windows executable and/or universal macOS application with Go."""
import argparse
import hashlib
import os
from pathlib import Path
import plistlib
import struct
import subprocess
import sys
from tempfile import TemporaryDirectory
import zipfile

here = Path(__file__).resolve().parent
os.chdir(here)
parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("output", type=Path)
parser.add_argument("build", type=Path)
parser.add_argument("platform", choices=("win", "mac", "all"), default="all", nargs="?")
parser.add_argument("--package-only", action="store_true",
                    help="Inspect archives and write SHA256SUMS without launching EM-Pet")
parser.add_argument("--adhoc", action="store_true",
                    help="Seal and verify the entire preview app on a Mac, without a developer identity")
args = parser.parse_args()
if args.adhoc and (sys.platform != "darwin" or args.platform == "win"):
    parser.error("--adhoc requires a macOS host and a Mac app")
out = args.output.resolve()
build = args.build.resolve()
if not out.is_dir():
    parser.error("Create the output directory first")
build.mkdir(parents=True, exist_ok=True)
exe = out / "EM-Pet-Windows-x64.exe"
windows_zip = out / "EM-Pet-Windows-x64.zip"
mac_zip = out / "EM-Pet-macOS-Universal.zip"
sums = out / "SHA256SUMS"
packages = []
if args.platform != "mac":
    packages.extend([exe, windows_zip])
if args.platform != "win":
    packages.append(mac_zip)
for path in packages + ([sums] if args.package_only else []):
    if path.exists() or path.is_symlink():
        raise FileExistsError(path)


def compile_pet(system, arch, path):
    flags = "-s -w" + (" -H=windowsgui" if system == "windows" else "")
    subprocess.run(["go", "build", "-trimpath", "-mod=readonly", "-buildvcs=false",
                    "-ldflags", flags, "-o", str(path), "."],
                   env=dict(os.environ, GOOS=system, GOARCH=arch, CGO_ENABLED="0"), check=True)
    return path


def add_file(archive, name, data, mode):
    # Fixed ZIP timestamp and explicit modes independent of the packaging host.
    entry = zipfile.ZipInfo(name)
    entry.create_system = 3
    entry.external_attr = mode << 16
    archive.writestr(entry, data, compress_type=zipfile.ZIP_DEFLATED)


def windows():
    compile_pet("windows", "amd64", exe)
    if not args.package_only:
        subprocess.run([exe, "--check"], check=True, timeout=20)
    data = exe.read_bytes()
    pe = struct.unpack_from("<I", data, 0x3c)[0]
    if (data[:2] != b"MZ" or struct.unpack_from("<4sH", data, pe) != (b"PE\0\0", 0x8664)
            or struct.unpack_from("<H", data, pe + 24 + 68)[0] != 2):
        raise ValueError("Expected Windows x64 GUI executable")
    name = "EM-Pet/EM-Pet.exe"
    with zipfile.ZipFile(windows_zip, "x") as z:
        add_file(z, name, data, 0o100755)
    with zipfile.ZipFile(windows_zip) as z:
        if z.namelist() != [name] or z.read(name) != data:
            raise ValueError("Windows archive differs from the standalone executable")
    print("Verified portable x64 EXE and ZIP. No Windows publisher signature.", flush=True)


def check_seal(app):
    subprocess.run(["/usr/bin/codesign", "--verify", "--strict", "--all-architectures",
                    "--verbose=2", app], check=True)
    subprocess.run(["/usr/bin/lipo", app / "Contents/MacOS/EMPet",
                    "-verify_arch", "arm64", "x86_64"], check=True)
    for arch in ("arm64", "x86_64"):
        report = subprocess.check_output(["/usr/bin/codesign", "--display", "--verbose=4",
                                          "--arch", arch, app], stderr=subprocess.STDOUT)
        if b"Signature=adhoc" not in report or b"Identifier=group.econmind.pet" not in report:
            raise ValueError("Incorrect preview signature for " + arch)
        print(arch, "ad hoc integrity verified. No Developer ID or notarization.", flush=True)


def mac():
    # Preserve the two Go slices for the existing release tooling.
    fat = bytearray(16384)
    struct.pack_into(">II", fat, 0, 0xcafebabe, 2)
    for i, arch in enumerate(("arm64", "amd64")):
        binary = compile_pet("darwin", arch, build / arch).read_bytes()
        magic, cpu, sub = struct.unpack_from("<III", binary)
        if magic != 0xfeedfacf or cpu != (0x100000c, 0x1000007)[i]:
            raise ValueError("Unexpected macOS architecture")
        fat.extend(bytes(-len(fat) % 16384))
        struct.pack_into(">IIIII", fat, 8 + i * 20, cpu, sub, len(fat), len(binary), 14)
        fat.extend(binary)
    info = dict(CFBundleName="EM-Pet", CFBundleDisplayName="EM-Pet", CFBundleExecutable="EMPet",
                CFBundleIconFile="Globe.icns", CFBundleIdentifier="group.econmind.pet",
                CFBundlePackageType="APPL", CFBundleVersion="3", CFBundleShortVersionString="1.2.0",
                LSMinimumSystemVersion="14.0", NSHighResolutionCapable=True)
    icon = subprocess.check_output(["go", "run", "-mod=readonly", "./tools/icns"])
    with TemporaryDirectory(dir=build) as tmp:
        root = Path(tmp)
        app = root / "EM-Pet.app"
        contents = app / "Contents"
        (contents / "MacOS").mkdir(parents=True)
        (contents / "Resources").mkdir()
        (contents / "Info.plist").write_bytes(plistlib.dumps(info))
        (contents / "Resources/Globe.icns").write_bytes(icon)
        program = contents / "MacOS/EMPet"
        program.write_bytes(fat)
        program.chmod(0o755)
        if args.adhoc:
            subprocess.run(["/usr/bin/codesign", "--force", "--sign", "-", "--timestamp=none",
                            "--identifier", info["CFBundleIdentifier"], app], check=True)
            check_seal(app)
        with zipfile.ZipFile(mac_zip, "x") as z:
            for path in sorted(app.rglob("*")):
                if path.is_file():
                    add_file(z, path.relative_to(root).as_posix(), path.read_bytes(),
                             0o100755 if path == program else 0o100644)
        with zipfile.ZipFile(mac_zip) as z:
            if z.testzip() or z.getinfo("EM-Pet.app/Contents/MacOS/EMPet").external_attr >> 16 != 0o100755:
                raise ValueError("Invalid macOS package")
        if args.adhoc:
            unpacked = root / "roundtrip"
            subprocess.run(["/usr/bin/ditto", "-x", "-k", mac_zip, unpacked], check=True)
            check_seal(unpacked / app.name)
    print(mac_zip, flush=True)


if args.platform != "mac":
    windows()
if args.platform != "win":
    mac()
if args.package_only:
    with sums.open("x", encoding="ascii", newline="\n") as ledger:
        for item in packages:
            ledger.write(hashlib.sha256(item.read_bytes()).hexdigest() + "  " + item.name + "\n")
    print(sums, flush=True)
