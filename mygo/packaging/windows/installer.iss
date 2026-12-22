; Windows installer of the Go version (Inno Setup 6.3 or later). The AppId,
; the install directory and the AppUserModelID are the 3.1 (Flutter)
; installer's, so that it installs over 3.1 as an upgrade, and so does
; WinSparkle, which runs it with /SILENT /SP- /NOICONS.
;
;   scripts/package.sh windows-x64|windows-arm64 with ISCC set runs:
;   iscc /DAppVersion=3.2.0 /DAppArch=x64 /DSourceDir=<the app's folder> \
;     /DOutputDir=<dir> /DOutputBaseFilename=<name> mygo\packaging\windows\installer.iss

#ifndef AppVersion
  #define AppVersion "0.0.0"
#endif
#ifndef AppArch
  #define AppArch "x64"
#endif
#ifndef SourceDir
  #error SourceDir is required: the folder package.sh made, with SPlayMusic.exe
#endif
#ifndef OutputDir
  #define OutputDir "..\..\..\dist"
#endif
#define AppUserModelId "Savior.SPlayMusic"

[Setup]
AppId={{A7C9E41B-5D82-4F6A-9E31-2B4C8D0F6E12}
AppName=S Play Music
AppVersion={#AppVersion}
AppPublisher=Savior
AppPublisherURL=https://github.com/Z-Savior-66/S-Play-Music
AppSupportURL=https://github.com/Z-Savior-66/S-Play-Music/issues
AppUpdatesURL=https://github.com/Z-Savior-66/S-Play-Music/releases
DefaultDirName={autopf}\S Play Music
DisableDirPage=no
DefaultGroupName=S Play Music
DisableProgramGroupPage=yes
LicenseFile=..\..\..\LICENSE
OutputDir={#OutputDir}
#ifdef OutputBaseFilename
OutputBaseFilename={#OutputBaseFilename}
#else
OutputBaseFilename=SPlayMusic-{#AppVersion}-windows-{#AppArch}-setup
#endif
SetupIconFile=app_icon.ico
UninstallDisplayIcon={app}\SPlayMusic.exe
Compression=lzma2
SolidCompression=yes
WizardStyle=modern
#if AppArch == "arm64"
ArchitecturesAllowed=arm64
ArchitecturesInstallIn64BitMode=arm64
#elif AppArch == "x64"
; x64compatible also lets x64 run emulated on Arm64 Windows, as 3.1's did.
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
#else
  #error Unsupported AppArch; expected x64 or arm64
#endif
PrivilegesRequiredOverridesAllowed=dialog
CloseApplications=yes

[Languages]
Name: "english"; MessagesFile: "compiler:Default.isl"

[Tasks]
Name: "desktopicon"; Description: "{cm:CreateDesktopIcon}"; GroupDescription: "{cm:AdditionalIcons}"; Flags: unchecked

[InstallDelete]
; What the Flutter app (3.0, 3.1) left in the folder: its engine, plugins and
; assets. The DLLs the Go version carries are installed again below.
Type: filesandordirs; Name: "{app}\data"
Type: files; Name: "{app}\*.dll"

[Files]
Source: "{#SourceDir}\*"; DestDir: "{app}"; Flags: ignoreversion recursesubdirs createallsubdirs

[Icons]
Name: "{autoprograms}\S Play Music"; Filename: "{app}\SPlayMusic.exe"; AppUserModelID: "{#AppUserModelId}"
Name: "{autodesktop}\S Play Music"; Filename: "{app}\SPlayMusic.exe"; AppUserModelID: "{#AppUserModelId}"; Tasks: desktopicon

[Registry]
; The app registers its icon (IconUri) itself, in its data folder, at start.
Root: HKCU; Subkey: "Software\Classes\AppUserModelId\{#AppUserModelId}"; ValueType: string; ValueName: "DisplayName"; ValueData: "S Play Music"; Flags: uninsdeletekey
Root: HKCU; Subkey: "Software\Classes\AppUserModelId\{#AppUserModelId}"; ValueType: none; ValueName: "IconUri"; Flags: deletevalue

[Run]
Filename: "{app}\SPlayMusic.exe"; Description: "{cm:LaunchProgram,S Play Music}"; Flags: nowait postinstall skipifsilent

[Code]
// The app keeps running in the tray when its window is closed (the default),
// and then neither the Restart Manager's request (CloseApplications) nor
// WinSparkle's (3.1) ends it: Setup waits at "Closing applications..." and the
// uninstaller leaves the running exe behind. So both end the copy that runs
// from {app} themselves first, and wait until its exe is free (it can stay
// locked a moment after the process ends); copies elsewhere, such as a
// portable one, keep running.
procedure StopAppRunningFrom(Dir: String);
var
  Exe, Script: String;
  ResultCode: Integer;
begin
  Dir := AddBackslash(Dir);
  StringChangeEx(Dir, '''', '''''', True);
  Exe := Dir + 'SPlayMusic.exe';
  // Exits 0 when none ran, 1 once they ended and the exe is free, 2 when it
  // stayed locked for 10 seconds.
  Script :=
    '$p = @(Get-CimInstance Win32_Process | Where-Object { $_.Name -eq ''SPlayMusic.exe'' -and ' +
    '$_.ExecutablePath -and $_.ExecutablePath.StartsWith(''' + Dir + ''', ''OrdinalIgnoreCase'') }); ' +
    'if ($p.Count -eq 0) { exit 0 }; ' +
    '$p | ForEach-Object { Stop-Process -Id $_.ProcessId -Force -ErrorAction SilentlyContinue }; ' +
    '$p | ForEach-Object { Wait-Process -Id $_.ProcessId -Timeout 10 -ErrorAction SilentlyContinue }; ' +
    'for ($i = 0; $i -lt 50; $i++) { if (-not (Test-Path -LiteralPath ''' + Exe + ''')) { exit 1 }; ' +
    'try { [IO.File]::Open(''' + Exe + ''', ''Open'', ''ReadWrite'', ''None'').Close(); exit 1 } ' +
    'catch { Start-Sleep -Milliseconds 200 } }; exit 2';
  Log('Stopping SPlayMusic.exe running from ' + ExpandConstant('{app}'));
  if Exec(ExpandConstant('{sys}\WindowsPowerShell\v1.0\powershell.exe'),
    '-NoProfile -NonInteractive -ExecutionPolicy Bypass -Command "' + Script + '"',
    '', SW_HIDE, ewWaitUntilTerminated, ResultCode) then
    Log(Format('Stopping SPlayMusic.exe: exit code %d', [ResultCode]))
  else
    Log('Stopping SPlayMusic.exe: ' + SysErrorMessage(ResultCode));
end;

function PrepareToInstall(var NeedsRestart: Boolean): String;
begin
  // Runs before Setup looks for applications using the files.
  StopAppRunningFrom(ExpandConstant('{app}'));
  Result := '';
end;

procedure CurUninstallStepChanged(CurUninstallStep: TUninstallStep);
begin
  if CurUninstallStep = usUninstall then
    StopAppRunningFrom(ExpandConstant('{app}'));
end;
