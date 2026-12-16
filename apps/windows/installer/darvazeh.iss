; Darvazeh installer for Windows (Inno Setup 6).
;
; Installs for the current user only: no administrator rights, nothing outside
; %LOCALAPPDATA%\Programs\Darvazeh and the user's own registry. The uninstaller
; runs "Darvazeh.exe --uninstall", which restores the proxy setting, Firefox
; and the login entry exactly as they were (through "darvazehd pac/firefox uninstall").
;
; iscc /DAppVersion=1.2.0 /DArch=x64 /DSrc=..\dist\x64 /DOut=..\dist darvazeh.iss

#ifndef AppVersion
  #define AppVersion "0.0.0"
#endif
#ifndef Arch
  #define Arch "x64"
#endif
#ifndef Src
  #define Src "..\dist\" + Arch
#endif
#ifndef Out
  #define Out "..\dist"
#endif

[Setup]
AppId={{6B3A8E9C-2C1F-4C7B-9E5D-0D6A5C1B2F11}
AppName=Darvazeh
AppVerName=Darvazeh {#AppVersion}
AppVersion={#AppVersion}
AppPublisher=Darvazeh
AppPublisherURL=https://github.com/darvazeh/darvazeh
AppSupportURL=https://github.com/darvazeh/darvazeh/issues
AppUpdatesURL=https://github.com/darvazeh/darvazeh/releases
VersionInfoVersion={#AppVersion}
DefaultDirName={localappdata}\Programs\Darvazeh
DisableDirPage=yes
DisableProgramGroupPage=yes
DisableReadyPage=yes
PrivilegesRequired=lowest
#if Arch == "arm64"
ArchitecturesAllowed=arm64
ArchitecturesInstallIn64BitMode=arm64
#else
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
#endif
MinVersion=10.0
OutputDir={#Out}
OutputBaseFilename=Darvazeh-{#AppVersion}-windows-{#Arch}-setup
SetupIconFile=..\src\Darvazeh\Assets\app.ico
UninstallDisplayIcon={app}\Darvazeh.exe
UninstallDisplayName=Darvazeh
WizardStyle=modern
Compression=lzma2/max
SolidCompression=yes
CloseApplications=no
LicenseFile=..\..\..\LICENSE

[Languages]
Name: "en"; MessagesFile: "compiler:Default.isl"

[Files]
; The self-contained WinUI 3 app (with .NET and the Windows App SDK) and darvazehd.exe.
Source: "{#Src}\*"; DestDir: "{app}"; Flags: ignoreversion recursesubdirs createallsubdirs
Source: "..\..\..\LICENSE"; DestDir: "{app}"; DestName: "LICENSE.txt"

[Icons]
Name: "{userprograms}\Darvazeh"; Filename: "{app}\Darvazeh.exe"; Comment: "Iranian websites from anywhere"
Name: "{userprograms}\Darvazeh settings"; Filename: "{app}\Darvazeh.exe"; Parameters: "--settings"; Comment: "Darvazeh settings"

[Run]
Filename: "{app}\Darvazeh.exe"; Description: "Start Darvazeh"; Flags: nowait postinstall

[UninstallRun]
Filename: "{app}\Darvazeh.exe"; Parameters: "--uninstall"; Flags: runhidden waituntilterminated; RunOnceId: "RestoreSettings"

[UninstallDelete]
Type: filesandordirs; Name: "{localappdata}\Darvazeh"
; darvazehd keeps its settings and server lists here (darvazehd -data)
Type: filesandordirs; Name: "{userappdata}\Darvazeh"

[Code]
// Stop a running Darvazeh before files are replaced or removed. The PAC falls
// back to DIRECT meanwhile, so browsing keeps working.
procedure StopDarvazeh();
var
  Code: Integer;
begin
  Exec(ExpandConstant('{sys}\taskkill.exe'), '/F /IM Darvazeh.exe', '', SW_HIDE, ewWaitUntilTerminated, Code);
  Exec(ExpandConstant('{sys}\taskkill.exe'), '/F /IM darvazehd.exe', '', SW_HIDE, ewWaitUntilTerminated, Code);
end;

function PrepareToInstall(var NeedsRestart: Boolean): String;
begin
  StopDarvazeh();
  Result := '';
end;

function InitializeUninstall(): Boolean;
begin
  StopDarvazeh();
  Result := True;
end;
