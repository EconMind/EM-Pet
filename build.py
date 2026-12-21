"""Build the Windows executable and/or the universal macOS application with Go."""
import argparse, os, plistlib, struct, subprocess, zipfile
from pathlib import Path

here = Path(__file__).resolve().parent
os.chdir(here)
parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("output", type=Path)
parser.add_argument("build", type=Path)
parser.add_argument("platform", choices=("win", "mac", "all"), default="all", nargs="?")
args = parser.parse_args()
out = args.output.resolve()
build = args.build.resolve()
build.mkdir(parents=True, exist_ok=True)
assert out.is_dir()
title = "EM-Pet"
image = here / "assets/music-box.webp"

def compile_pet(system, arch, exe):
    flags = "-s -w" + (" -H=windowsgui" if system=="windows" else "")
    subprocess.run(["go","build","-trimpath","-mod=readonly","-buildvcs=false",
                    "-ldflags",flags,"-o",str(exe),"."],
                   env=dict(os.environ,GOOS=system,GOARCH=arch,CGO_ENABLED="0"),check=True)
    return exe

def windows():
    exe = out / "EM-Pet-Windows-x64.exe"
    if exe.exists():
        raise FileExistsError(exe)
    compile_pet("windows", "amd64", exe)
    subprocess.run([exe, "--check"], check=True, timeout=20)
    print(f"{exe} (unsigned local build)", flush=True)
    # Use Explorer's Extract All dialog, with the same native executable.
    archive = out / "EM-Pet-Windows-x64.zip"
    with zipfile.ZipFile(archive, "x", zipfile.ZIP_DEFLATED) as z:
        z.write(exe, "EM-Pet/EM-Pet.exe")
    print(archive, flush=True)

def mac():
    # Universal Mach-O, retaining the linker's per-slice signatures.
    fat = bytearray(16384)
    struct.pack_into(">II",fat,0,0xcafebabe,2)
    for i, arch in enumerate(("arm64","amd64")):
        binary=compile_pet("darwin",arch,build / arch).read_bytes()
        magic,cpu,sub=struct.unpack_from("<III",binary)
        assert magic==0xfeedfacf and cpu==(0x100000c,0x1000007)[i]
        fat.extend(bytes(-len(fat)%16384))
        struct.pack_into(">IIIII",fat,8+i*20,cpu,sub,len(fat),len(binary),14)
        fat.extend(binary)
    info=dict(CFBundleName=title,CFBundleDisplayName=title,CFBundleExecutable="EMPet",
              CFBundleIconFile="Globe.icns",CFBundleIdentifier="group.econmind.pet",
              CFBundlePackageType="APPL",CFBundleVersion="3",CFBundleShortVersionString="1.2.0",
              LSMinimumSystemVersion="14.0",NSHighResolutionCapable=True)
    icons=b""
    for kind,n in [(b"ic07",128),(b"ic08",256),(b"ic09",512)]:
        png=subprocess.check_output(["ffmpeg","-v","error","-i",str(image),"-vf",f"scale={n}:{n}","-c:v","png","-f","image2pipe","-"])
        icons+=kind+struct.pack(">I",8+len(png))+png
    package=out/"EM-Pet-macOS-Universal.zip"
    with zipfile.ZipFile(package,"x",zipfile.ZIP_DEFLATED) as z:
        prefix=title+".app/Contents/"
        for name,data,mode in [("Info.plist",plistlib.dumps(info),0o100644),
                              ("MacOS/EMPet",fat,0o100755),
                              ("Resources/Globe.icns",b"icns"+struct.pack(">I",len(icons)+8)+icons,0o100644)]:
            entry=zipfile.ZipInfo(prefix+name)
            entry.create_system=3
            entry.external_attr=mode<<16
            z.writestr(entry,data,compress_type=zipfile.ZIP_DEFLATED)
    print(package,flush=True)

if args.platform != "mac": windows()
if args.platform != "win": mac()
