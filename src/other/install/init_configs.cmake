function(CopyNotPresent FROM_DIR IN_FILE TO_DIR)
	if(NOT EXISTS "${TO_DIR}/${IN_FILE}")
		file(COPY "${FROM_DIR}/${IN_FILE}" DESTINATION "${TO_DIR}" FILE_PERMISSIONS OWNER_WRITE OWNER_READ GROUP_READ)
	endif()
endfunction(CopyNotPresent)

set(INSTALL_SOURCE "${CMAKE_CURRENT_LIST_DIR}")

# ---------------------------------------------------------------
set(INSTALL_DEST "$ENV{XDG_CONFIG_HOME}")

if("${INSTALL_DEST}" STREQUAL "")
	if(WIN32)
		set(INSTALL_DEST "$ENV{LOCALAPPDATA}/trueblocks")
	elseif(APPLE)
		set(INSTALL_DEST "$ENV{HOME}/Library/Application Support/TrueBlocks")
	else()
		set(INSTALL_DEST "$ENV{HOME}/.local/share/trueblocks")
	endif()
endif()

file(MAKE_DIRECTORY
    "${INSTALL_DEST}"
    "${INSTALL_DEST}/config/qrl"
    "${INSTALL_DEST}/cache/qrl"
    "${INSTALL_DEST}/unchained/qrl"
    "${INSTALL_DEST}/abis"
)
# A legacy local config takes precedence over shipping new defaults.
if(NOT EXISTS "${INSTALL_DEST}/trueBlocks.toml")
    CopyNotPresent("${INSTALL_SOURCE}" "qblocks.toml" "${INSTALL_DEST}")
endif()
