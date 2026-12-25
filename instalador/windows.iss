; Instalador do Windows. Uso: iscc /DProduto=Aiba /DVersao=2.1.0 instalador\windows.iss
#define Ide (Produto == "Macaco")
[Setup]
#if Ide
AppId={{6F0B1C1E-6B0B-4E0B-9E0C-A1BA00000002}
AppName=Macaco
AppComments=A IDE da linguagem Aiba
OutputBaseFilename=Macaco-Windows
SetupIconFile=macaco.ico
UninstallDisplayIcon={app}\macaco.ico
#else
AppId={{6F0B1C1E-6B0B-4E0B-9E0C-A1BA00000001}
AppName=Aiba
AppComments=A linguagem de programação para criar IA
OutputBaseFilename=Aiba-Windows
SetupIconFile=aiba.ico
UninstallDisplayIcon={app}\aiba.ico
#endif
AppVersion={#Versao}
AppPublisher=Veiga Softwares
AppPublisherURL=https://www.veigasoftwares.com.br
DefaultDirName={autopf}\{#Produto}
DisableProgramGroupPage=yes
DisableDirPage=auto
PrivilegesRequired=lowest
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
ChangesEnvironment=yes
ChangesAssociations=yes
CloseApplications=force
WizardStyle=modern
Compression=lzma2
SolidCompression=yes
OutputDir=..\saida

[Languages]
Name: "pt"; MessagesFile: "compiler:Languages\BrazilianPortuguese.isl"

[Files]
Source: "..\pronto\windows\aiba.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\exemplos\*"; DestDir: "{app}\exemplos"; Flags: ignoreversion
#if Ide
Source: "..\pronto\windows\macaco.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "macaco.ico"; DestDir: "{app}"
#endif
Source: "aiba.ico"; DestDir: "{app}"

[Tasks]
#if Ide
Name: "area"; Description: "Criar um atalho na área de trabalho"
#endif

[Icons]
#if Ide
Name: "{autoprograms}\Macaco"; Filename: "{app}\macaco.exe"; IconFilename: "{app}\macaco.ico"
Name: "{autodesktop}\Macaco"; Filename: "{app}\macaco.exe"; IconFilename: "{app}\macaco.ico"; Tasks: area
#else
Name: "{autoprograms}\Aiba"; Filename: "{app}\aiba.exe"; IconFilename: "{app}\aiba.ico"; WorkingDir: "{userdocs}"
#endif

[Registry]
#if Ide
Root: HKCU; Subkey: "Software\Classes\.aiba"; ValueType: string; ValueData: "Aiba.Programa"; Flags: uninsdeletevalue
Root: HKCU; Subkey: "Software\Classes\Aiba.Programa"; ValueType: string; ValueData: "Programa em Aiba"; Flags: uninsdeletekey
Root: HKCU; Subkey: "Software\Classes\Aiba.Programa\DefaultIcon"; ValueType: string; ValueData: "{app}\aiba.ico"
Root: HKCU; Subkey: "Software\Classes\Aiba.Programa\shell\open\command"; ValueType: string; ValueData: """{app}\macaco.exe"" ""%1"""
#endif

[Run]
#if Ide
Filename: "{app}\macaco.exe"; Description: "Abrir o Macaco"; Flags: postinstall nowait skipifsilent
#endif

[Code]
const Chave = 'Environment';
procedure CurStepChanged(Passo: TSetupStep);
var P: string;
begin
  if Passo <> ssPostInstall then exit;
  if not RegQueryStringValue(HKCU, Chave, 'Path', P) then P := '';
  if Pos(';' + Uppercase(ExpandConstant('{app}')) + ';', ';' + Uppercase(P) + ';') > 0 then exit;
  if (P <> '') and (P[Length(P)] <> ';') then P := P + ';';
  RegWriteExpandStringValue(HKCU, Chave, 'Path', P + ExpandConstant('{app}'));
end;
procedure CurUninstallStepChanged(Passo: TUninstallStep);
var P, A: string; I: Integer;
begin
  if Passo <> usPostUninstall then exit;
  if not RegQueryStringValue(HKCU, Chave, 'Path', P) then exit;
  A := ExpandConstant('{app}');
  P := ';' + P + ';';
  I := Pos(';' + Uppercase(A) + ';', Uppercase(P));
  if I = 0 then exit;
  Delete(P, I, Length(A) + 1);
  while (P <> '') and (P[1] = ';') do Delete(P, 1, 1);
  while (P <> '') and (P[Length(P)] = ';') do Delete(P, Length(P), 1);
  RegWriteExpandStringValue(HKCU, Chave, 'Path', P);
end;
