; Build inputs and the release version come from build.ps1.
[Setup]
AppId={{0BCB8086-4E14-4CF9-98F6-7BE1F3D7CEF3}
AppName=Exitnode
AppVersion={#ReleaseVersion}
VersionInfoVersion={#ReleaseVersion}.0
VersionInfoDescription=Exitnode Setup
DefaultDirName={localappdata}\Programs\Exitnode
DisableDirPage=yes
DisableProgramGroupPage=yes
PrivilegesRequired=lowest
ArchitecturesAllowed=x64os
ArchitecturesInstallIn64BitMode=x64os
MinVersion=10.0.22000
CloseApplications=no
RestartApplications=no
WizardStyle=modern
Compression=lzma2
SolidCompression=yes
SetupIconFile={#AppIcon}
UninstallDisplayIcon={app}\Exitnode.ico
OutputBaseFilename=Exitnode-{#ReleaseVersion}-windows-x64-setup

[Languages]
Name: "english"; MessagesFile: "compiler:Default.isl"
Name: "russian"; MessagesFile: "compiler:Languages\Russian.isl"

[CustomMessages]
english.LaunchExitnode=Open Exitnode and choose a role
russian.LaunchExitnode=Открыть Exitnode и выбрать роль
english.WebView2Required=Exitnode could not install WebView2. Connect to the internet and run Setup again.
russian.WebView2Required=Не удалось установить WebView2. Подключитесь к интернету и запустите установщик снова.
english.CloseExitnode=Exit Exitnode from the tray and close its windows, then try again.
russian.CloseExitnode=Выйдите из Exitnode через меню в трее, закройте его окна и повторите попытку.
english.StopRoute=Turn off the Exitnode route and system proxy in the client panel before uninstalling.
russian.StopRoute=Выключите маршрут и системный прокси в панели клиента Exitnode перед удалением.
english.CheckRulesFailed=Windows could not check the Exitnode firewall rules. Run the uninstaller again from your Windows account.
russian.CheckRulesFailed=Windows не смогла проверить правила Exitnode. Повторите удаление из своей учётной записи.

[Files]
Source: "{#AppExe}"; DestDir: "{app}"; DestName: "Exitnode.exe"; Flags: ignoreversion
Source: "{#AppIcon}"; DestDir: "{app}"; DestName: "Exitnode.ico"; Flags: ignoreversion
Source: "{#WebViewSetup}"; DestName: "MicrosoftEdgeWebview2Setup.exe"; Flags: dontcopy

[Icons]
Name: "{userprograms}\Exitnode"; Filename: "{app}\Exitnode.exe"; WorkingDir: "{app}"; IconFilename: "{app}\Exitnode.ico"; Comment: "Exitnode v{#ReleaseVersion}"

[Run]
Filename: "{app}\Exitnode.exe"; WorkingDir: "{app}"; Description: "{cm:LaunchExitnode}"; Flags: nowait postinstall skipifsilent

[Code]
const
  WebViewKey = 'Software\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}';
  FirewallKey = 'SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\FirewallRules';

{ GPT: Use the machine or per-user Evergreen runtime and install it only when absent. }
function HasWebView2: Boolean;
var
  Version: String;
begin
  Result :=
    (RegQueryStringValue(HKLM32, WebViewKey, 'pv', Version) and (Version <> '') and (Version <> '0.0.0.0')) or
    (RegQueryStringValue(HKCU, WebViewKey, 'pv', Version) and (Version <> '') and (Version <> '0.0.0.0'));
end;

{ GPT: Never terminate the installed application on behalf of setup or uninstall. }
function InstalledAppIsInUse: Boolean;
var
  AppPath: String;
  Lock: TFileStream;
begin
  AppPath := ExpandConstant('{app}\Exitnode.exe');
  Result := False;
  if not FileExists(AppPath) then exit;
  try
    Lock := TFileStream.Create(AppPath, fmOpenReadWrite or fmShareExclusive);
    Lock.Free;
  except
    Result := True;
  end;
end;

{ GPT: Prepare WebView2 before enabling the installer to write application files. }
function PrepareToInstall(var NeedsRestart: Boolean): String;
var
  ExitCode: Integer;
begin
  Result := '';
  if InstalledAppIsInUse then begin
    Result := CustomMessage('CloseExitnode');
    exit;
  end;
  if HasWebView2 then exit;
  ExtractTemporaryFile('MicrosoftEdgeWebview2Setup.exe');
  if not Exec(ExpandConstant('{tmp}\MicrosoftEdgeWebview2Setup.exe'), '/silent /install', '', SW_HIDE,
      ewWaitUntilTerminated, ExitCode) or not HasWebView2 then
    Result := CustomMessage('WebView2Required');
end;

{ GPT: Detect persistent rules from this account, including after an interrupted client session. }
function QueryManagedRules(var Found: Boolean): Boolean;
var
  Output: TExecOutput;
  ExitCode, StartAt, I: Integer;
  Line, Sid, Prefix, Rule: String;
  Names: TArrayOfString;
begin
  Result := False;
  Found := False;
  if not ExecAndCaptureOutput(ExpandConstant('{sys}\whoami.exe'), '/user /fo csv /nh', '', SW_HIDE,
      ewWaitUntilTerminated, ExitCode, Output) or (ExitCode <> 0) or Output.Error or
      (GetArrayLength(Output.StdOut) = 0) then exit;
  Line := Trim(Output.StdOut[0]);
  StartAt := Pos('","S-1-', Line);
  if (StartAt = 0) or (Line[Length(Line)] <> '"') then exit;
  Sid := Copy(Line, StartAt + 3, Length(Line) - StartAt - 3);
  Prefix := '|Name=Exitnode-ManagedApp-' + Sid + '-';
  if RegKeyExists(HKLM, FirewallKey) then begin
    if not RegGetValueNames(HKLM, FirewallKey, Names) then exit;
    for I := 0 to GetArrayLength(Names) - 1 do
      if RegQueryStringValue(HKLM, FirewallKey, Names[I], Rule) and (Pos(Prefix, Rule) > 0) then begin
        Found := True;
        break;
      end;
  end;
  Result := True;
end;

{ GPT: Keep the recovery panel installed while it is needed to restore network settings. }
function InitializeUninstall: Boolean;
var
  HasRules: Boolean;
  Problem: String;
begin
  Problem := '';
  if FileExists(ExpandConstant('{localappdata}\exitnode\sysproxy.json')) then
    Problem := CustomMessage('StopRoute')
  else if not QueryManagedRules(HasRules) then
    Problem := CustomMessage('CheckRulesFailed')
  else if HasRules then
    Problem := CustomMessage('StopRoute')
  else if InstalledAppIsInUse then
    Problem := CustomMessage('CloseExitnode');
  Result := Problem = '';
  if not Result then
    SuppressibleMsgBox(Problem, mbError, MB_OK, IDOK);
end;