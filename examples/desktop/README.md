# V14 digit lab

Draw one digit with the mouse. Right-click to erase, hold Shift for half-strength ink, press C to clear or E for the example. The window shows the closest digit, logical processors reported by Windows and available physical memory. It works offline and stores no drawings. A nonempty grid always gets a guess, even for a scribble.

## From the compiler checkout

Run `zmath new desktop DigitLab` to create a new folder. It combines the panel with the same classifier and 5,120 V14 weights used by `zmath q digit`. Run the following inside that new folder on Windows with a MinGW-compatible compiler, for example Zig 0.14.

~~~powershell
zmath run main.zm
zig cc -std=c17 -O2 window.c -o DigitLab.exe -luser32 -lgdi32 "-Wl,--subsystem,windows"
.\DigitLab.exe --self-test
.\DigitLab.exe
~~~

The first command checks the portable logic and returns 1. The native self-test uses an invisible window and returns exit status 0 on success. With PowerShell use `Start-Process -FilePath .\DigitLab.exe -ArgumentList '--self-test' -Wait -PassThru -WindowStyle Hidden` to read the exit status for a GUI executable.

## Change the application

Edit main.zm to change the input rules, component layout, ink conversion or model score. The C adapter owns the window, GDI resources, counters and palette. The four names below are the only host callbacks. The ordinary VM executes their stand-ins to test event logic. A native build calls the address supplied by the window. Rebuild into a fresh folder to preserve the original header.

~~~powershell
New-Item -ItemType Directory -Path trial
Copy-Item window.c,weights.h -Destination trial
zmath emit-host main.zm -o trial/panel.h --bind ink,put_ink,device,draw
zig cc -std=c17 -O2 trial/window.c -o trial/DigitLab.exe -luser32 -lgdi32 "-Wl,--subsystem,windows"
~~~

The model is derived from E. Alpaydin and C. Kaynak's [Optdigits](https://doi.org/10.24432/C50P49) (1998), CC BY 4.0. The training pixels were centered, clustered and encoded using V14. Each of 80 learned centers has 64 weights. See NOTICE and LICENSE for attribution.
