; Munazzil installer (Inno Setup 6, free for any use).
; First dialog is the language chooser (English / العربية), like the
; reference installer the user showed; the Arabic pages run right to left.
; Per-user install: no admin prompt, nothing outside the user's own folders.
; The app fetches yt-dlp/FFmpeg itself on first use (verified by checksum),
; so the installer ships no third-party binaries.

#define AppVersion "0.9.0"

[Setup]
AppId={{A7F3E9C2-4B1D-4E5F-9C8A-2D6B7E0F1A3B}
AppName=Munazzil
AppVersion={#AppVersion}
AppVerName=Munazzil {#AppVersion}
AppPublisher=Sudan Net Team
DefaultDirName={autopf}\Munazzil
PrivilegesRequired=lowest
PrivilegesRequiredOverridesAllowed=commandline
DefaultGroupName=Munazzil
OutputDir=..\dist
OutputBaseFilename=Munazzil-Setup
SetupIconFile=..\assets\munazzil.ico
UninstallDisplayIcon={app}\munazzil.exe
Compression=lzma2
SolidCompression=yes
WizardStyle=modern
ShowLanguageDialog=yes
UsePreviousLanguage=no
LicenseFile=..\LICENSE

; The language list lives in langs.inc. The installer workflow regenerates it
; from every translation Inno Setup itself ships (Arabic first, English second).
#include "langs.inc"

[Files]
Source: "..\dist\munazzil.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\extension\*"; DestDir: "{app}\extension"; Flags: ignoreversion recursesubdirs
Source: "..\README.md"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\THIRD_PARTY_NOTICES.md"; DestDir: "{app}"; Flags: ignoreversion skipifsourcedoesntexist

[Icons]
Name: "{group}\Munazzil"; Filename: "{app}\munazzil.exe"
Name: "{autodesktop}\Munazzil"; Filename: "{app}\munazzil.exe"; Tasks: desktopicon

[Tasks]
Name: "desktopicon"; Description: "{cm:CreateDesktopIcon}"; GroupDescription: "{cm:AdditionalIcons}"

[Run]
Filename: "{app}\munazzil.exe"; Description: "{cm:LaunchProgram,Munazzil}"; Flags: nowait postinstall skipifsilent
