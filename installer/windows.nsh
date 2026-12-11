!include "FileFunc.nsh"

; VPN233 is a system-wide, administrator-installed app. The installer starts
; per-user because MyGo generates RequestExecutionLevel=user; this hook
; relaunches it once through UAC, then continues with an elevated token.
;
; The app itself stays a normal user process. The TUN helper is registered
; during setup, so enabling TUN later never prompts UAC.
!macro customInit
  UserInfo::GetAccountType
  Pop $0
  StrCmp $0 "Admin" vpn233Elevated
  IfSilent 0 vpn233ElevateVisible
  ClearErrors
  ExecShell "runas" "$EXEPATH" "/S /ELEVATED"
  IfErrors vpn233ElevateVisible
  SetErrorLevel 0
  Quit
vpn233ElevateVisible:
  ClearErrors
  ExecShell "runas" "$EXEPATH" "/ELEVATED"
  SetErrorLevel 0
  Quit
vpn233Elevated:
  SetShellVarContext all
  SetRegView 64
  Delete "$PROFILE\AppData\Roaming\Microsoft\Windows\Start Menu\Programs\VPN233.lnk"
  Delete "$PROFILE\Desktop\VPN233.lnk"
  ReadRegStr $0 HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\com.neko233.vpn233" "InstallLocation"
  StrCmp $0 "" 0 vpn233CheckOldDefault
  ReadRegStr $0 HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\com.neko233.vpn233" "InstallLocation"
  StrCmp $0 "" 0 vpn233KeepInstallDir
  StrCpy $INSTDIR "C:\VPN\VPN233"
  Goto vpn233KeepInstallDir
vpn233CheckOldDefault:
  ; v0.7 and earlier installed per-user under LocalAppData. Move those users
  ; to the system-wide default on their first v0.8.1 install.
  StrCmp $0 "$PROFILE\AppData\Local\Programs\VPN233" 0 vpn233KeepInstallDir
  StrCpy $INSTDIR "C:\VPN\VPN233"
vpn233KeepInstallDir:
!macroend

; Runs elevated, after MyGo has copied the app and bundled mihomo.exe.
!macro customInstall
  SetShellVarContext all
  SetRegView 64
  ; MyGo's updater replaces files in-place as the logged-on user. Keep the
  ; install directory writable so auto-update works without another UAC.
  ExecWait 'icacls "$INSTDIR" /grant *S-1-5-32-545:(OI)(CI)M' $0

  ; Register the TUN helper for this user while the installer is already
  ; elevated. $APPDATA follows SetShellVarContext all here (ProgramData), so
  ; use the real user profile for the app's data directory.
  ExecWait '"$INSTDIR\VPN233.exe" --install-tun-task --data "$PROFILE\AppData\Roaming\VPN233"' $0

  ; System-wide Add/Remove Programs entry.
  WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\com.neko233.vpn233" "DisplayName" "VPN233"
  ${GetFileVersion} "$INSTDIR\VPN233.exe" $0
  WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\com.neko233.vpn233" "DisplayVersion" "$0"
  WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\com.neko233.vpn233" "InstallLocation" "$INSTDIR"
  WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\com.neko233.vpn233" "UninstallString" '"$INSTDIR\Uninstall.exe"'
  WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\com.neko233.vpn233" "DisplayIcon" "$INSTDIR\VPN233.exe"
  WriteRegDWORD HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\com.neko233.vpn233" "NoModify" 1
  WriteRegDWORD HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\com.neko233.vpn233" "NoRepair" 1
  System::Call 'shell32::SHChangeNotify(i 0x08000000, i 0, i 0, i 0)'
  SetErrorLevel 0
!macroend

; The uninstaller may run without elevation. Removing the hidden task and
; ProgramData helper needs admin; the installer leaves the task's helper in a
; protected folder. Best-effort cleanup keeps a stale task from pointing at a
; deleted executable.
!macro customUnInstall
  SetShellVarContext all
  SetRegView 64
  ; The uninstaller is per-user; this helper elevates once to remove the
  ; hidden task, protected ProgramData files, system shortcuts and HKLM entry.
  ExecWait '"$INSTDIR\VPN233.exe" --uninstall-cleanup' $0
  Delete "$SMPROGRAMS\VPN233.lnk"
  Delete "$DESKTOP\VPN233.lnk"
  nsExec::Exec 'schtasks /End /TN "VPN233Core"'
  Pop $0
  nsExec::Exec 'schtasks /Delete /TN "VPN233Core" /F'
  Pop $0
  RMDir /r "$COMMONAPPDATA\VPN233"
  DeleteRegKey HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\com.neko233.vpn233"
!macroend