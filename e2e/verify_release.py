"""Check release artifacts without unpacking user-controlled paths."""

import argparse
import hashlib
from pathlib import Path, PurePosixPath
import re
import stat
import subprocess
import tempfile
import zipfile


TARGETS = ("linux-amd64", "linux-arm64", "darwin-amd64", "darwin-arm64", "windows-amd64")


def require(condition, message):
    if not condition:
        raise ValueError(message)


def package_name(version, target):
    require(target in TARGETS, f"Unsupported package target {target}")
    require(re.fullmatch(r"[0-9][0-9A-Za-z.+-]*", version), "Invalid release version")
    return f"scopeweaver-{version}-{target}"


def read_package(archive, root, target, revision):
    windows = target.startswith("windows-")
    program = "scopeweaver.exe" if windows else "scopeweaver"
    launcher = "start.bat" if windows else "start.sh"
    with zipfile.ZipFile(archive) as z:
        names = set()
        for item in z.infolist():
            path = PurePosixPath(item.filename)
            require(item.filename.startswith(root + "/") and ".." not in path.parts
                    and "\\" not in item.filename and not stat.S_ISLNK(item.external_attr >> 16),
                    f"Invalid path {item.filename}")
            require(path not in names, f"Duplicate entry {path}")
            names.add(path)
        require(z.testzip() is None, "Invalid ZIP checksum")
        for filename in (launcher, "LICENSE", "THIRD_PARTY_NOTICES.txt", "config.example.json"):
            expected = subprocess.check_output(["git", "cat-file", "blob", f"{revision}:{filename}"])
            if filename == "start.bat":
                expected = expected.replace(b"\r\n", b"\n").replace(b"\n", b"\r\n")
            require(z.read(f"{root}/{filename}") == expected, f"Incorrect {filename}")
        if not windows:
            for filename in (program, launcher):
                require(z.getinfo(f"{root}/{filename}").external_attr >> 16 & 0o111,
                        f"Missing execute permission on {filename}")
        return program, z.read(f"{root}/{program}")


def check_web(binary, web):
    files = [p for p in web.rglob("*") if p.is_file()]
    require((web / "index.html").is_file() and any((web / "_next/static").rglob("*.js")),
            "Missing frontend export")
    for file in files:
        content = file.read_bytes()
        require(content and content in binary, f"Missing embedded frontend file {file.relative_to(web)}")
    return len(files)


def check_metadata(metadata, target, revision):
    fields = dict(re.findall(r"(?m)^\s*build\s+(\S+?)=(.*)$", metadata))
    goos, arch = target.split("-")
    for key, expected in (("GOOS", goos), ("GOARCH", arch), ("vcs.revision", revision), ("vcs.modified", "false")):
        require(fields.get(key) == expected, f"Unexpected {key} for {target}")


def verify(directory, version, target, revision, web):
    root = package_name(version, target)
    archive = directory / (root + ".zip")
    require(list(directory.glob("*.zip")) == [archive], f"Expected only {archive.name}")
    program, payload = read_package(archive, root, target, revision)
    files = check_web(payload, web)
    with tempfile.TemporaryDirectory() as tmp:
        executable = Path(tmp) / program
        executable.write_bytes(payload)
        metadata = subprocess.check_output(["go", "version", "-m", str(executable)], text=True)
        check_metadata(metadata, target, revision)
        executable.chmod(0o700)
        subprocess.run([str(executable), "-h"], cwd=tmp, check=True, timeout=30)
    print(f"Verified {target} at {revision}, {files} embedded files, launcher, notices and native smoke")


def manifest(directory, version):
    names = sorted(package_name(version, target) + ".zip" for target in TARGETS)
    require(sorted(p.name for p in directory.glob("*.zip")) == names, "Expected exactly five verified archives")
    lines = []
    for name in names:
        with (directory / name).open("rb") as stream:
            lines.append(f"{hashlib.file_digest(stream, 'sha256').hexdigest()}  {name}\n")
    (directory / "SHA256SUMS").write_text("".join(lines), encoding="ascii", newline="\n")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("version")
    parser.add_argument("--directory", type=Path, default=Path("dist"))
    parser.add_argument("--web", type=Path, default=Path("web/out"))
    mode = parser.add_mutually_exclusive_group(required=True)
    mode.add_argument("--target", choices=TARGETS)
    mode.add_argument("--manifest", action="store_true")
    args = parser.parse_args()
    version = args.version.removeprefix("v")
    if args.manifest:
        manifest(args.directory, version)
    else:
        revision = subprocess.check_output(["git", "rev-parse", "HEAD"], text=True).strip()
        verify(args.directory, version, args.target, revision, args.web)
