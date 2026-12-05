; SDM's Windows installer (Inno Setup 6). Built by tools/installer/build.ps1,
; which passes /DAppVersion=... and, when a certificate is set up, /DSign with /Smdmsign=...
;
; Install for the current user (no administrator rights, %LOCALAPPDATA%\Programs) or for
; everyone (Program Files); the wizard asks. Tasks: browser integration (native messaging host
; for Chrome, Edge, Brave and Firefox), .torrent files and magnet links, start with Windows, a
; desktop shortcut. A running SDM is asked to save and quit first (/exit). Uninstalling asks
; whether to keep the download list and settings; removing them also removes SDM's sign-ins from
; Windows Credential Manager (sdm --forget-sign-ins).

#ifndef AppVersion
  #define AppVersion "1.0.0"
#endif
#define AppName "Sudan Download Manager"
; The wizard art: art (current panel) or art-mogran (the Nile confluence candidate): iscc /DArtDir=art-mogran
#ifndef ArtDir
  #define ArtDir "art"
#endif
#define AppExe "sdm.exe"
#define HostExe "sdm-nmhost.exe"
#define Root "..\.."
#define Bin Root + "\target\release"

[Setup]
; SDM has its own AppId (the original program's differs), so both can be installed side by side. Never change it again: upgrades and the uninstaller find the installation by it.
AppId={{8AB95E35-1C5B-47A0-B5C4-6FF00B5671CB}
AppName={cm:AppDisplayName}
AppVersion={#AppVersion}
AppVerName={cm:AppDisplayName} {#AppVersion}
AppPublisher=Softara Team
AppPublisherURL=https://softara.yoo7.com/
AppSupportURL=https://github.com/softara1/sdm/issues
AppUpdatesURL=https://github.com/softara1/sdm/releases
AppCopyright=© Awad Alsudani / Softara Team. GPL-3.0-or-later
DefaultDirName={autopf}\SDM
DisableProgramGroupPage=yes
PrivilegesRequired=lowest
PrivilegesRequiredOverridesAllowed=dialog
; The Run entry is the installing user's, also when installing for everyone.
UsedUserAreasWarning=no
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
MinVersion=10.0
WizardStyle=modern
WizardImageFile={#ArtDir}\wizard-100.bmp,{#ArtDir}\wizard-150.bmp,{#ArtDir}\wizard-200.bmp
WizardSmallImageFile={#ArtDir}\small-100.bmp,{#ArtDir}\small-150.bmp,{#ArtDir}\small-200.bmp
SetupIconFile={#Root}\crates\app\assets\icons\app\mdm.ico
UninstallDisplayIcon={app}\{#AppExe}
UninstallDisplayName={cm:AppDisplayName}
OutputDir={#Root}\target\dist
OutputBaseFilename=SDM-setup
; A 64 MB dictionary (#25): an 8 MB one (lzma2/max) only finds what repeats close by in the
; solid archive. A few MB smaller; building needs about 750 MB of memory, installing 64 MB.
Compression=lzma2/ultra64
SolidCompression=yes
ChangesAssociations=yes
; A running SDM is asked to quit by [Code] (it holds the mutex SDM.Running);
; AppMutex isn't used because it would refuse to start before that. Restart Manager is the
; fallback for anything else holding the files (a browser running the host).
CloseApplications=yes
VersionInfoVersion={#AppVersion}
VersionInfoCompany=Softara Team
VersionInfoCopyright=© Awad Alsudani / Softara Team. GPL-3.0-or-later
VersionInfoOriginalFileName=SDM-setup.exe
VersionInfoDescription={#AppName} setup
VersionInfoTextVersion={#AppVersion}
VersionInfoProductName={#AppName}
#ifdef Sign
SignTool=mdmsign
SignedUninstaller=yes
  #define SignFlag "signonce"
#else
  #define SignFlag ""
#endif

; Every interface language (i18n/languages.tsv): tools/installer/languages.py writes the list and
; the translations of the messages below. The wizard starts in Windows' display language.
#include "languages.iss"

[Messages]
; The install-mode dialog shows the setup file's name for %1; use the display name instead.
lang_en.PrivilegesRequiredOverrideText1={#AppName} can be installed for all users (requires administrative privileges) or for you only.
lang_en.PrivilegesRequiredOverrideText2={#AppName} can only be installed for you, or for all users (requires administrative privileges).
lang_ar.PrivilegesRequiredOverrideText1=يمكن تثبيت منزّل سودان لجميع المستخدمين (يتطلب صلاحيات المسؤول) أو لك وحدك.
lang_ar.PrivilegesRequiredOverrideText2=يمكن تثبيت منزّل سودان لك وحدك، أو لجميع المستخدمين (يتطلب صلاحيات المسؤول).

[CustomMessages]
lang_en.AppDisplayName={#AppName}
lang_ar.ExtLink=إضافة المتصفح
lang_en.ExtLink=browser extension
lang_en.CreditBy=Softara Team
lang_en.CreditLink=softara.yoo7.com
lang_en.TaskBrowser=Set up &browser integration (Chrome, Edge, Brave, Firefox)
lang_en.TaskTorrents=Open .&torrent files and magnet links with {#AppName}
lang_en.TaskStartup=Start {#AppName} when &Windows starts
lang_en.TaskGroupOther=Other:
lang_en.Launch=Start {#AppName}
lang_en.KeepData=Also delete your download list and settings?%n%nYour downloaded files are not touched either way.

[Tasks]
Name: "browser"; Description: "{cm:TaskBrowser}"
Name: "torrents"; Description: "{cm:TaskTorrents}"
Name: "startup"; Description: "{cm:TaskStartup}"
Name: "desktopicon"; Description: "{cm:CreateDesktopIcon}"; GroupDescription: "{cm:TaskGroupOther}"; Flags: unchecked

[Files]
Source: "art\stamp-wiz.bmp"; DestDir: "{tmp}"; Flags: dontcopy
Source: "{#Bin}\{#AppExe}"; DestDir: "{app}"; Flags: ignoreversion {#SignFlag}
Source: "{#Bin}\{#HostExe}"; DestDir: "{app}"; Flags: ignoreversion {#SignFlag}
Source: "{#Bin}\sdm-cli.exe"; DestDir: "{app}"; Flags: ignoreversion {#SignFlag}
Source: "{#Bin}\sdm-mcp.exe"; DestDir: "{app}"; Flags: ignoreversion {#SignFlag}
; The extension, for "Load unpacked" (Chromium) and about:debugging (Firefox) until it is in
; the stores.
Source: "{#Root}\target\extension\chromium\*"; DestDir: "{app}\extension\chromium"; Flags: ignoreversion recursesubdirs
Source: "{#Root}\target\extension\sdm-firefox.xpi"; DestDir: "{app}\extension"; Flags: ignoreversion
Source: "ext-steps-en.txt"; DestDir: "{app}\extension"; DestName: "STEPS-en.txt"; Flags: ignoreversion
Source: "ext-steps-ar.txt"; DestDir: "{app}\extension"; DestName: "STEPS-ar.txt"; Flags: ignoreversion
Source: "{#Root}\LICENSE"; DestDir: "{app}"; DestName: "LICENSE.txt"; Flags: ignoreversion
Source: "{#Root}\ATTRIBUTION.md"; DestDir: "{app}"; DestName: "ATTRIBUTION.txt"; Flags: ignoreversion
Source: "{#Root}\NOTICE.md"; DestDir: "{app}"; DestName: "NOTICE.txt"; Flags: ignoreversion
Source: "{#Root}\help\*"; DestDir: "{app}\help"; Flags: ignoreversion recursesubdirs createallsubdirs skipifsourcedoesntexist

[Icons]
Name: "{autoprograms}\{cm:AppDisplayName}"; Filename: "{app}\{#AppExe}"
Name: "{autodesktop}\{cm:AppDisplayName}"; Filename: "{app}\{#AppExe}"; Tasks: desktopicon
Name: "{autoprograms}\{cm:AppDisplayName} - {cm:ExtLink}"; Filename: "{app}\extension"

[Registry]
; The language chosen in the wizard ({language}: "lang_" + a languages.tsv code with "_" for "-",
; see languages.py inno_name). The app
; takes it on its first start, when it has no language setting yet (settings.rs), then deletes it.
Root: HKCU; Subkey: "Software\SDM"; ValueType: string; ValueName: "InstallLanguage"; ValueData: "{language}"; Flags: uninsdeletevalue uninsdeletekeyifempty
; Start with Windows: the same value Options -> "Launch on startup" writes and reads, with the
; argument that starts SDM in the notification area (#226; win32.rs startup_command).
Root: HKCU; Subkey: "Software\Microsoft\Windows\CurrentVersion\Run"; ValueType: string; ValueName: "SDM"; ValueData: """{app}\{#AppExe}"" /startup"; Flags: uninsdeletevalue; Tasks: startup
; .torrent files and magnet links (HKA: the user's or everyone's classes, as installed).
Root: HKA; Subkey: "Software\Classes\SDM.torrent"; ValueType: string; ValueName: ""; ValueData: "Torrent file"; Flags: uninsdeletekey; Tasks: torrents
Root: HKA; Subkey: "Software\Classes\SDM.torrent\DefaultIcon"; ValueType: string; ValueName: ""; ValueData: "{app}\{#AppExe},0"; Tasks: torrents
Root: HKA; Subkey: "Software\Classes\SDM.torrent\shell\open\command"; ValueType: string; ValueName: ""; ValueData: """{app}\{#AppExe}"" ""%1"""; Tasks: torrents
Root: HKA; Subkey: "Software\Classes\.torrent"; ValueType: string; ValueName: ""; ValueData: "SDM.torrent"; Flags: uninsdeletekeyifempty; Tasks: torrents
Root: HKA; Subkey: "Software\Classes\.torrent\OpenWithProgids"; ValueType: string; ValueName: "SDM.torrent"; ValueData: ""; Flags: uninsdeletevalue uninsdeletekeyifempty; Tasks: torrents
Root: HKA; Subkey: "Software\Classes\magnet"; ValueType: string; ValueName: ""; ValueData: "URL:Magnet link"; Tasks: torrents
Root: HKA; Subkey: "Software\Classes\magnet"; ValueType: string; ValueName: "URL Protocol"; ValueData: ""; Tasks: torrents
Root: HKA; Subkey: "Software\Classes\magnet\DefaultIcon"; ValueType: string; ValueName: ""; ValueData: "{app}\{#AppExe},0"; Tasks: torrents
Root: HKA; Subkey: "Software\Classes\magnet\shell\open\command"; ValueType: string; ValueName: ""; ValueData: """{app}\{#AppExe}"" ""%1"""; Tasks: torrents

[Run]
Filename: "{app}\{#HostExe}"; Parameters: "--register"; Flags: runhidden; Tasks: browser; Check: not IsAdminInstallMode
Filename: "{app}\{#HostExe}"; Parameters: "--register --all-users"; Flags: runhidden; Tasks: browser; Check: IsAdminInstallMode
Filename: "{app}\{#AppExe}"; Description: "{cm:Launch}"; Flags: nowait postinstall skipifsilent
; Update now in SDM runs this setup silently with /relaunch=1: SDM starts again once installed,
; as the user (not as the administrator an all-users update asked for).
Filename: "{app}\{#AppExe}"; Parameters: "/updated"; Flags: nowait runasoriginaluser; Check: Relaunch

[UninstallRun]
Filename: "{app}\{#HostExe}"; Parameters: "--unregister"; Flags: runhidden; RunOnceId: "UnregisterUser"; Check: not IsAdminInstallMode
Filename: "{app}\{#HostExe}"; Parameters: "--unregister --all-users"; Flags: runhidden; RunOnceId: "UnregisterAll"; Check: IsAdminInstallMode

[UninstallDelete]
Type: files; Name: "{app}\com.softara.sdm.host*.json"

[Code]

{ The credit line on every page, bottom left on the button row: who made it, and a link to the forum. }
procedure CreditLinkClick(Sender: TObject);
var
  Code: Integer;
begin
  ShellExec('open', 'https://softara.yoo7.com', '', '', SW_SHOWNORMAL, ewNoWait, Code);
end;

{ The author's seal, faint, at the bottom right of every page of the wizard (behind the text). }
procedure AddStamps;
var
  I: Integer;
  Img: TBitmapImage;
  Pg: TNewNotebookPage;
  Host: TWinControl;
  Names: array[0..1] of TWinControl;
begin
  ExtractTemporaryFile('stamp-wiz.bmp');
  Names[0] := WizardForm.WelcomePage;
  Names[1] := WizardForm.FinishedPage;
  for I := 0 to 1 do
  begin
    Host := Names[I];
    Img := TBitmapImage.Create(WizardForm);
    Img.Parent := Host;
    Img.Bitmap.LoadFromFile(ExpandConstant('{tmp}\stamp-wiz.bmp'));
    Img.Stretch := True;
    Img.Width := ScaleX(100);
    Img.Height := ScaleY(100);
    { Inside the white margin, under the text: its right edge is the text's right edge. }
    if I = 0 then
      Img.Left := WizardForm.WelcomeLabel2.Left + WizardForm.WelcomeLabel2.Width - Img.Width
    else
      Img.Left := WizardForm.FinishedLabel.Left + WizardForm.FinishedLabel.Width - Img.Width;
    Img.Top := WizardForm.ClientHeight - WizardForm.ClientHeight div 5 - Img.Height - ScaleY(20);
    Img.SendToBack;
  end;
  for I := 0 to WizardForm.InnerNotebook.PageCount - 1 do
  begin
    Pg := WizardForm.InnerNotebook.Pages[I];
    Img := TBitmapImage.Create(WizardForm);
    Img.Parent := Pg;
    Img.Bitmap.LoadFromFile(ExpandConstant('{tmp}\stamp-wiz.bmp'));
    Img.Stretch := True;
    Img.Width := ScaleX(100);
    Img.Height := ScaleY(100);
    Img.Left := Pg.Width - Img.Width - ScaleX(4);
    Img.Top := Pg.Height - Img.Height - ScaleY(4);
    Img.Anchors := [akRight, akBottom];
    Img.SendToBack;
  end;
end;

procedure InitializeWizard();
var
  By: TNewStaticText;
begin
  { Only the team's name shows; the name itself is the link. }
  By := TNewStaticText.Create(WizardForm);
  By.Parent := WizardForm;
  By.Caption := ExpandConstant('{cm:CreditBy}');
  By.AutoSize := True;
  By.Cursor := crHand;
  By.Font.Style := By.Font.Style + [fsUnderline];
  By.Font.Color := clHotLight;
  By.Left := ScaleX(20);
  By.Top := WizardForm.CancelButton.Top + (WizardForm.CancelButton.Height - By.Height) div 2;
  By.OnClick := @CreditLinkClick;
  AddStamps;
end;
const
  RunningMutex = 'SDM.Running';

{ /relaunch=1 on the command line (SDM's Update now): start SDM again after installing. }
function Relaunch: Boolean;
begin
  Result := ExpandConstant('{param:relaunch|0}') = '1';
end;

{ Ask a running SDM to save and quit, and wait up to 15 s for it. }
procedure ExitRunningApp(Exe: String);
var
  Code, Waited: Integer;
begin
  if CheckForMutexes(RunningMutex) and FileExists(Exe) then
  begin
    Exec(Exe, '/exit', '', SW_HIDE, ewWaitUntilTerminated, Code);
    Waited := 0;
    while CheckForMutexes(RunningMutex) and (Waited < 15000) do
    begin
      Sleep(250);
      Waited := Waited + 250;
    end;
  end;
end;

function PrepareToInstall(var NeedsRestart: Boolean): String;
begin
  ExitRunningApp(ExpandConstant('{app}\{#AppExe}'));
  Result := '';
end;

function InitializeUninstall(): Boolean;
begin
  ExitRunningApp(ExpandConstant('{app}\{#AppExe}'));
  Result := True;
end;

{ Remove a class key only while it still points at us (another program may have taken over
  magnet links or .torrent files since). }
procedure ForgetIfOurs(Key, Ours: String);
var
  Value: String;
begin
  if RegQueryStringValue(HKA, Key + '\shell\open\command', '', Value) and (Pos(Lowercase(Ours), Lowercase(Value)) > 0) then
    RegDeleteKeyIncludingSubkeys(HKA, Key);
end;

{ Asked before the files go (the sign-ins are removed by SDM itself), the list and settings
  removed after. A silent uninstall keeps both. }
var
  RemoveData: Boolean;

procedure CurUninstallStepChanged(CurUninstallStep: TUninstallStep);
var
  Value, Data: String;
  Code: Integer;
begin
  Data := ExpandConstant('{userappdata}\sdm');
  if CurUninstallStep = usUninstall then
  begin
    ForgetIfOurs('Software\Classes\magnet', ExpandConstant('{app}\{#AppExe}'));
    if RegQueryStringValue(HKA, 'Software\Classes\.torrent', '', Value) and (Value = 'SDM.torrent') then
      RegDeleteValue(HKA, 'Software\Classes\.torrent', '');
    RemoveData := False;
    if DirExists(Data) and not UninstallSilent() then
      RemoveData := MsgBox(CustomMessage('KeepData'), mbConfirmation, MB_YESNO or MB_DEFBUTTON2) = IDYES;
    { The sign-ins SDM keeps in Windows Credential Manager (only SDM's own entries). }
    if RemoveData then
      Exec(ExpandConstant('{app}\{#AppExe}'), '--forget-sign-ins', '', SW_HIDE, ewWaitUntilTerminated, Code);
  end;
  if (CurUninstallStep = usPostUninstall) and RemoveData then
    DelTree(Data, True, True, True);
end;
