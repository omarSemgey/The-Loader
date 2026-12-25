[Setup]
AppId={{7E0B6C1A-3D5E-4B7A-9C55-2A1F8E6D4B90}
AppName=The Loader
AppVersion=1.0.0
AppPublisher=Omar Semgey
DefaultDirName={localappdata}\Programs\The Loader
PrivilegesRequired=lowest
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
DisableProgramGroupPage=yes
OutputDir=..\..
OutputBaseFilename=The-Loader-windows-x86_64-setup
SetupIconFile=..\..\windows-root\the-loader.ico
UninstallDisplayIcon={app}\the-loader.ico
Compression=lzma2
SolidCompression=yes
; "force" because closing the window only hides it in the tray
CloseApplications=force
ChangesAssociations=yes

[Files]
Source: "..\..\windows-root\*"; DestDir: "{app}"; Flags: recursesubdirs ignoreversion

[Tasks]
Name: desktopicon; Description: "Create a desktop shortcut"; Flags: unchecked

[Icons]
Name: "{autoprograms}\The Loader"; Filename: "{app}\bin\the-loader.exe"; IconFilename: "{app}\the-loader.ico"
Name: "{autodesktop}\The Loader"; Filename: "{app}\bin\the-loader.exe"; IconFilename: "{app}\the-loader.ico"; Tasks: desktopicon

[Registry]
; Browser native messaging hosts
Root: HKCU; Subkey: "Software\Mozilla\NativeMessagingHosts\the_loader"; ValueType: string; ValueData: "{app}\bin\the_loader_firefox.json"; Flags: uninsdeletekey
Root: HKCU; Subkey: "Software\Google\Chrome\NativeMessagingHosts\the_loader"; ValueType: string; ValueData: "{app}\bin\the_loader_chrome.json"; Flags: uninsdeletekey
Root: HKCU; Subkey: "Software\Chromium\NativeMessagingHosts\the_loader"; ValueType: string; ValueData: "{app}\bin\the_loader_chrome.json"; Flags: uninsdeletekey
; magnet: links
Root: HKCU; Subkey: "Software\Classes\magnet"; ValueType: string; ValueData: "URL:Magnet link"; Flags: uninsdeletekey
Root: HKCU; Subkey: "Software\Classes\magnet"; ValueType: string; ValueName: "URL Protocol"; ValueData: ""
Root: HKCU; Subkey: "Software\Classes\magnet\shell\open\command"; ValueType: string; ValueData: """{app}\bin\the-loader.exe"" ""%1"""

[UninstallRun]
Filename: "{sys}\taskkill.exe"; Parameters: "/F /IM the-loader.exe"; Flags: runhidden; RunOnceId: "StopTheLoader"

[Run]
Filename: "{app}\bin\the-loader.exe"; Description: "Open The Loader"; Flags: nowait postinstall skipifsilent
