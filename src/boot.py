from pathlib import Path
from shutil import copy2

cmdline = Path("/boot/firmware/cmdline.txt")
config = Path("/boot/firmware/config.txt")
arguments = cmdline.read_text().strip().split()
settings = config.read_text()
if not any(line.strip().startswith("dtoverlay=vc4-kms-v3d")
           for line in settings.splitlines()):
    raise SystemExit("Das vc4-kms-v3d-Overlay muss in /boot/firmware/config.txt aktiv sein.")

for path in (cmdline, config):
    backup = path.with_name(path.name + ".vor-ascii-aquarium")
    if not backup.exists():
        copy2(path, backup)

arguments = [arg for arg in arguments
             if not arg.startswith(("video=HDMI-A-1:", "consoleblank="))]
arguments += ["video=HDMI-A-1:1920x1080@60D", "consoleblank=0"]
cmdline.write_text(" ".join(arguments) + "\n")
marker = "# ASCII Aquarium: CEC-Einschalten beim Firmwarestart verhindern"
if marker not in settings:
    config.write_text(settings.rstrip() + f"\n\n[all]\n{marker}\nhdmi_ignore_cec_init=1\n")
