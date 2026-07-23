Unicode true
SetCompressor /SOLID lzma
ManifestDPIAware true
ManifestSupportedOS all

!define WAILS_CONFIG "..\wails.json"
!define DEFAULT_BUILD_DIR "..\build\bin"
!define GENERATED_METADATA "Generated.AppInfo.nsh"
!define APP_ICON "..\build\windows\icon.ico"
!define WIZARD_IMAGE_SOURCE "..\build\appicon.png"
!define WIZARD_IMAGE "Generated.WizardImage.bmp"
!define INSTALLER_OUTPUT_DIR "..\artifacts\installer"

!system 'powershell -NoProfile -ExecutionPolicy Bypass -File "Generate-NsisMetadata.ps1" -ConfigPath "${WAILS_CONFIG}" -BuildDir "${DEFAULT_BUILD_DIR}" -OutputPath "${GENERATED_METADATA}"'
!system 'powershell -NoProfile -ExecutionPolicy Bypass -File "Prepare-NsisAssets.ps1" -IconPath "${WIZARD_IMAGE_SOURCE}" -OutputPath "${WIZARD_IMAGE}"'
!system 'powershell -NoProfile -ExecutionPolicy Bypass -Command "New-Item -ItemType Directory -Force -Path \"${INSTALLER_OUTPUT_DIR}\" | Out-Null"'
!include "${GENERATED_METADATA}"

!include "MUI2.nsh"
!include "FileFunc.nsh"
!include "LogicLib.nsh"
!include "Sections.nsh"

!define APP_PROGID "${APP_NAME}.Markdown"
!define APP_FILE_ICON "${APP_NAME}.ico"
!define APP_HELP_URL "https://github.com/X-Lucifer"
!define APP_SUPPORT_URL "https://github.com/X-Lucifer"
!define APP_UPDATE_URL "https://github.com/X-Lucifer"

!define MUI_ABORTWARNING
!define MUI_ICON "${APP_ICON}"
!define MUI_UNICON "${APP_ICON}"
!define MUI_WELCOMEFINISHPAGE_BITMAP "${WIZARD_IMAGE}"
!define MUI_FINISHPAGE_RUN "$INSTDIR\${APP_EXE}"
!define MUI_FINISHPAGE_RUN_TEXT "Launch ${APP_NAME}"
!define MUI_LANGDLL_REGISTRY_ROOT HKCU
!define MUI_LANGDLL_REGISTRY_KEY "Software\${APP_NAME}"
!define MUI_LANGDLL_REGISTRY_VALUENAME "InstallerLanguage"

Name "${APP_NAME}"
OutFile "${INSTALLER_OUTPUT_DIR}\${APP_NAME}-win-x64.exe"
InstallDir "$LOCALAPPDATA\Programs\${APP_NAME}"
InstallDirRegKey HKCU "Software\${APP_NAME}" "InstallDir"
RequestExecutionLevel user
ShowInstDetails nevershow
ShowUninstDetails nevershow
BrandingText "${APP_NAME}"
XPStyle on

VIProductVersion "${APP_VERSION4}"
VIAddVersionKey /LANG=1033 "ProductName" "${APP_NAME}"
VIAddVersionKey /LANG=1033 "CompanyName" "${APP_COMPANY}"
VIAddVersionKey /LANG=1033 "LegalCopyright" "${APP_COPYRIGHT}"
VIAddVersionKey /LANG=1033 "FileDescription" "${APP_NAME} Setup"
VIAddVersionKey /LANG=1033 "FileVersion" "${APP_VERSION}"
VIAddVersionKey /LANG=1033 "ProductVersion" "${APP_VERSION}"

!if /FileExists "${APP_BUILD_DIR}\${APP_EXE}"
!else
    !error "Wails build output not found: ${APP_BUILD_DIR}\${APP_EXE}"
!endif

!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_COMPONENTS
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH

!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES

!insertmacro MUI_LANGUAGE "SimpChinese"
!insertmacro MUI_LANGUAGE "English"

LangString UninstallFailedText ${LANG_SIMPCHINESE} "The installed version could not be removed. Setup will exit."
LangString UninstallFailedText ${LANG_ENGLISH} "The installed version could not be removed. Setup will exit."
LangString SectionApp ${LANG_SIMPCHINESE} "安装 ${APP_NAME}"
LangString SectionApp ${LANG_ENGLISH} "Install ${APP_NAME}"
LangString SectionAssociateMarkdown ${LANG_SIMPCHINESE} "关联 .md 文件"
LangString SectionAssociateMarkdown ${LANG_ENGLISH} "Associate .md files"
LangString SectionAppDescription ${LANG_SIMPCHINESE} "安装 ${APP_NAME} 应用程序和快捷方式。"
LangString SectionAppDescription ${LANG_ENGLISH} "Install ${APP_NAME} and its shortcuts."
LangString SectionAssociateMarkdownDescription ${LANG_SIMPCHINESE} "使用 ${APP_NAME} 图标显示 .md 文件，双击时直接打开并编辑。"
LangString SectionAssociateMarkdownDescription ${LANG_ENGLISH} "Use the ${APP_NAME} icon for .md files and open them directly for viewing and editing."

Function .onInit
    !insertmacro MUI_LANGDLL_DISPLAY

    ReadRegStr $0 HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\${APP_NAME}" "UninstallString"
    ${If} $0 == ""
        ReadRegStr $0 HKCU "Software\${APP_NAME}" "InstallDir"
        ${If} $0 != ""
            StrCpy $0 "$\"$0\Uninstall.exe$\""
        ${EndIf}
    ${EndIf}

    ${If} $0 != ""
        ExecWait '$0 /S' $1
        ReadRegStr $2 HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\${APP_NAME}" "UninstallString"
        ${If} $2 != ""
            MessageBox MB_ICONSTOP "$(UninstallFailedText)"
            Abort
        ${EndIf}
    ${EndIf}
FunctionEnd

Section "$(SectionApp)" SecInstall
    SectionIn RO
    SetOutPath "$INSTDIR"
    File /r "${APP_BUILD_DIR}\*.*"
    File /oname=${APP_FILE_ICON} "${APP_ICON}"

    WriteUninstaller "$INSTDIR\Uninstall.exe"
    WriteRegStr HKCU "Software\${APP_NAME}" "InstallDir" "$INSTDIR"

    CreateDirectory "$SMPROGRAMS\${APP_NAME}"
    CreateShortcut "$SMPROGRAMS\${APP_NAME}\${APP_NAME}.lnk" "$INSTDIR\${APP_EXE}" "" "$INSTDIR\${APP_EXE}" 0
    CreateShortcut "$SMPROGRAMS\${APP_NAME}\Uninstall ${APP_NAME}.lnk" "$INSTDIR\Uninstall.exe"
    CreateShortcut "$DESKTOP\${APP_NAME}.lnk" "$INSTDIR\${APP_EXE}" "" "$INSTDIR\${APP_EXE}" 0

    WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\${APP_NAME}" "DisplayName" "${APP_NAME}"
    WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\${APP_NAME}" "DisplayVersion" "${APP_VERSION}"
    WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\${APP_NAME}" "Publisher" "${APP_COMPANY}"
    WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\${APP_NAME}" "HelpLink" "${APP_HELP_URL}"
    WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\${APP_NAME}" "URLInfoAbout" "${APP_SUPPORT_URL}"
    WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\${APP_NAME}" "URLUpdateInfo" "${APP_UPDATE_URL}"
    WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\${APP_NAME}" "InstallLocation" "$INSTDIR"
    WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\${APP_NAME}" "DisplayIcon" "$INSTDIR\${APP_EXE}"
    WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\${APP_NAME}" "UninstallString" "$\"$INSTDIR\Uninstall.exe$\""
    WriteRegDWORD HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\${APP_NAME}" "NoModify" 1
    WriteRegDWORD HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\${APP_NAME}" "NoRepair" 1

    ${GetSize} "$INSTDIR" "/S=0K" $0 $1 $2
    WriteRegDWORD HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\${APP_NAME}" "EstimatedSize" "$0"
SectionEnd

Section "$(SectionAssociateMarkdown)" SecAssociateMarkdown
    ReadRegStr $0 HKCU "Software\Classes\.md" ""
    ${If} $0 != "${APP_PROGID}"
        WriteRegStr HKCU "Software\${APP_NAME}" "PreviousMdProgId" "$0"
    ${EndIf}

    WriteRegStr HKCU "Software\Classes\${APP_PROGID}" "" "Markdown Document"
    WriteRegStr HKCU "Software\Classes\${APP_PROGID}\DefaultIcon" "" "$INSTDIR\${APP_FILE_ICON},0"
    WriteRegStr HKCU "Software\Classes\${APP_PROGID}\shell\open\command" "" "$\"$INSTDIR\${APP_EXE}$\" $\"%1$\""
    WriteRegStr HKCU "Software\Classes\.md" "" "${APP_PROGID}"
    WriteRegStr HKCU "Software\Classes\.md\OpenWithProgids" "${APP_PROGID}" ""
    System::Call 'shell32::SHChangeNotify(i 0x08000000, i 0, p 0, p 0)'
SectionEnd

!insertmacro MUI_FUNCTION_DESCRIPTION_BEGIN
    !insertmacro MUI_DESCRIPTION_TEXT ${SecInstall} "$(SectionAppDescription)"
    !insertmacro MUI_DESCRIPTION_TEXT ${SecAssociateMarkdown} "$(SectionAssociateMarkdownDescription)"
!insertmacro MUI_FUNCTION_DESCRIPTION_END

Section "Uninstall"
    Delete "$DESKTOP\${APP_NAME}.lnk"
    Delete "$SMPROGRAMS\${APP_NAME}\${APP_NAME}.lnk"
    Delete "$SMPROGRAMS\${APP_NAME}\Uninstall ${APP_NAME}.lnk"
    RMDir "$SMPROGRAMS\${APP_NAME}"

    DeleteRegKey HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\${APP_NAME}"

    ReadRegStr $0 HKCU "Software\Classes\.md" ""
    ${If} $0 == "${APP_PROGID}"
        ReadRegStr $1 HKCU "Software\${APP_NAME}" "PreviousMdProgId"
        ${If} $1 == ""
            DeleteRegValue HKCU "Software\Classes\.md" ""
        ${Else}
            WriteRegStr HKCU "Software\Classes\.md" "" "$1"
        ${EndIf}
    ${EndIf}
    DeleteRegValue HKCU "Software\Classes\.md\OpenWithProgids" "${APP_PROGID}"
    DeleteRegKey HKCU "Software\Classes\${APP_PROGID}"
    DeleteRegKey HKCU "Software\${APP_NAME}"
    System::Call 'shell32::SHChangeNotify(i 0x08000000, i 0, p 0, p 0)'
    RMDir /r "$INSTDIR"
SectionEnd
