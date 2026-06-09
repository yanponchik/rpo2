# 1. Flutter вызывает CMake и генерирует build/windows/x64/ (Visual Studio проект).
# 2. Собирается terminal_native.dll из native/terminal_native.c (NFC, MIFARE).
# 3. Собирается terminal_app.exe из runner/ (окно Windows + движок Flutter).
# 4. Шаг install копирует рядом с .exe:
#    - terminal_native.dll, libnfc.dll
#    - flutter_windows.dll, flutter_assets/, icudtl.dat
# 5. Dart (FFI) грузит terminal_native.dll из папки с exe.
#
# Исходник .c лежит в репозитории; .dll появляется только после сборки в build/.
# 

cmake_minimum_required(VERSION 3.14)
project(terminal_app LANGUAGES CXX C)

# Имя exe-файла приложения (terminal_app.exe).
set(BINARY_NAME "terminal_app")

cmake_policy(VERSION 3.14...3.25)

# Режимы сборки: Debug (flutter run), Profile, Release (flutter build --release).
get_property(IS_MULTICONFIG GLOBAL PROPERTY GENERATOR_IS_MULTI_CONFIG)
if(IS_MULTICONFIG)
  set(CMAKE_CONFIGURATION_TYPES "Debug;Profile;Release"
    CACHE STRING "" FORCE)
else()
  if(NOT CMAKE_BUILD_TYPE AND NOT CMAKE_CONFIGURATION_TYPES)
    set(CMAKE_BUILD_TYPE "Debug" CACHE
      STRING "Flutter build mode" FORCE)
    set_property(CACHE CMAKE_BUILD_TYPE PROPERTY STRINGS
      "Debug" "Profile" "Release")
  endif()
endif()

# Profile использует те же флаги линковки, что и Release.
set(CMAKE_EXE_LINKER_FLAGS_PROFILE "${CMAKE_EXE_LINKER_FLAGS_RELEASE}")
set(CMAKE_SHARED_LINKER_FLAGS_PROFILE "${CMAKE_SHARED_LINKER_FLAGS_RELEASE}")
set(CMAKE_C_FLAGS_PROFILE "${CMAKE_C_FLAGS_RELEASE}")
set(CMAKE_CXX_FLAGS_PROFILE "${CMAKE_CXX_FLAGS_RELEASE}")

add_definitions(-DUNICODE -D_UNICODE)

# Общие настройки компилятора для C++ (runner, плагины).
function(APPLY_STANDARD_SETTINGS TARGET)
  target_compile_features(${TARGET} PUBLIC cxx_std_17)
  target_compile_options(${TARGET} PRIVATE /W4 /WX /wd"4100")
  target_compile_options(${TARGET} PRIVATE /EHsc)
  target_compile_definitions(${TARGET} PRIVATE "_HAS_EXCEPTIONS=0")
  target_compile_definitions(${TARGET} PRIVATE "$<$<CONFIG:Debug>:_DEBUG>")
endfunction()

# Правила Flutter: flutter_windows.dll, assets, AOT и т.д.
set(FLUTTER_MANAGED_DIR "${CMAKE_CURRENT_SOURCE_DIR}/flutter")
add_subdirectory(${FLUTTER_MANAGED_DIR})

# Сборка .exe (main.cpp, окно, связка с Flutter).
add_subdirectory("runner")

# --- Наша native-библиотека для PN532 (FFI из Dart) ---
# SHARED на Windows = terminal_native.dll
# Заголовки libnfc только для компиляции; сама libnfc.dll подгружается в рантайме из C.
add_library(terminal_native SHARED "native/terminal_native.c")
target_compile_definitions(terminal_native PRIVATE "UNICODE" "_UNICODE" "_CRT_SECURE_NO_WARNINGS")
target_include_directories(terminal_native PRIVATE "C:/libs/libnfc/include")

# Плагины Flutter (если есть).
include(flutter/generated_plugins.cmake)


# Установка (install): копирование файлов в папку с exe 
# BUILD_BUNDLE_DIR = build/windows/x64/runner/Debug (или Release/Profile).
# Без этого шага flutter run не найдёт DLL и assets рядом с приложением.
set(BUILD_BUNDLE_DIR "$<TARGET_FILE_DIR:${BINARY_NAME}>")
set(CMAKE_VS_INCLUDE_INSTALL_TO_DEFAULT_BUILD 1)
if(CMAKE_INSTALL_PREFIX_INITIALIZED_TO_DEFAULT)
  set(CMAKE_INSTALL_PREFIX "${BUILD_BUNDLE_DIR}" CACHE PATH "..." FORCE)
endif()

set(INSTALL_BUNDLE_DATA_DIR "${CMAKE_INSTALL_PREFIX}/data")
set(INSTALL_BUNDLE_LIB_DIR "${CMAKE_INSTALL_PREFIX}")

# terminal_app.exe
install(TARGETS ${BINARY_NAME} RUNTIME DESTINATION "${CMAKE_INSTALL_PREFIX}"
  COMPONENT Runtime)

# terminal_native.dll — сюда же копируется для DynamicLibrary.open('terminal_native.dll').
install(TARGETS terminal_native RUNTIME DESTINATION "${CMAKE_INSTALL_PREFIX}"
  COMPONENT Runtime)

# libnfc.dll для LoadLibrary в terminal_native.c (PN532).
install(FILES "C:/libs/libnfc/build-local/libnfc/libnfc.dll"
  DESTINATION "${CMAKE_INSTALL_PREFIX}"
  OPTIONAL
  COMPONENT Runtime)

install(FILES "${FLUTTER_ICU_DATA_FILE}" DESTINATION "${INSTALL_BUNDLE_DATA_DIR}"
  COMPONENT Runtime)

install(FILES "${FLUTTER_LIBRARY}" DESTINATION "${INSTALL_BUNDLE_LIB_DIR}"
  COMPONENT Runtime)

if(PLUGIN_BUNDLED_LIBRARIES)
  install(FILES "${PLUGIN_BUNDLED_LIBRARIES}"
    DESTINATION "${INSTALL_BUNDLE_LIB_DIR}"
    COMPONENT Runtime)
endif()

# Доп. native assets из пакетов (папка может отсутствовать — тогда install пропускается).
set(NATIVE_ASSETS_DIR "${PROJECT_BUILD_DIR}native_assets/windows/")
if(EXISTS "${NATIVE_ASSETS_DIR}")
  install(DIRECTORY "${NATIVE_ASSETS_DIR}"
     DESTINATION "${INSTALL_BUNDLE_LIB_DIR}"
     COMPONENT Runtime)
endif()

# flutter_assets/ — картинки, шрифты, Dart-код в bundle.
set(FLUTTER_ASSET_DIR_NAME "flutter_assets")
install(CODE "
  file(REMOVE_RECURSE \"${INSTALL_BUNDLE_DATA_DIR}/${FLUTTER_ASSET_DIR_NAME}\")
  " COMPONENT Runtime)
install(DIRECTORY "${PROJECT_BUILD_DIR}/${FLUTTER_ASSET_DIR_NAME}"
  DESTINATION "${INSTALL_BUNDLE_DATA_DIR}" COMPONENT Runtime)

# AOT-компиляция Dart только для Profile/Release (в Debug не нужна).
install(FILES "${AOT_LIBRARY}" DESTINATION "${INSTALL_BUNDLE_DATA_DIR}"
  CONFIGURATIONS Profile;Release
  COMPONENT Runtime)
