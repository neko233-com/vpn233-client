; VPN233 installer defaults to C:\VPN\VPN233 on fresh installs.
;
; MyGo's generated installer starts with %LOCALAPPDATA%\Programs\VPN233. This
; hook only replaces that default: an existing install keeps the folder
; recorded by the previous installer, so updates and user-chosen folders are
; never moved.
!macro customInit
  ReadRegStr $0 HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\com.neko233.vpn233" "InstallLocation"
  StrCmp $0 "" 0 vpn233KeepInstallDir
  StrCpy $INSTDIR "C:\VPN\VPN233"
vpn233KeepInstallDir:
!macroend

; The TUN helper task is created on demand by the app. Remove it on uninstall
; so it cannot point at a deleted executable.
!macro customUnInstall
  nsExec::Exec 'schtasks /End /TN "VPN233Core"'
  Pop $0
  nsExec::Exec 'schtasks /Delete /TN "VPN233Core" /F'
  Pop $0
  RMDir /r "$COMMONAPPDATA\VPN233"
!macroend

