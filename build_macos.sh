#!/bin/bash

# 1. Configuration
APP_NAME="myapp"
GO_MAIN="main.go"
RESOURCES=("config.yaml" "data")
DEPLOY_DIR="deploy"

# macOS specific
MACOS_ARCH="arm64" # or "amd64"

# 2. Build the Go application
echo "Building Go application for macOS (${MACOS_ARCH})..."
GOOS=darwin GOARCH=${MACOS_ARCH} go build -o "${APP_NAME}" "${GO_MAIN}"
if [ $? -ne 0 ]; then
    echo "Go build failed."
    exit 1
fi

# 3. Create the .app bundle structure
echo "Creating .app bundle..."
APP_BUNDLE="${APP_NAME}.app"
rm -rf "${APP_BUNDLE}" # Clean previous bundle
MACOS_DIR="${APP_BUNDLE}/Contents/MacOS"
RESOURCES_DIR="${APP_BUNDLE}/Contents/Resources"

mkdir -p "${MACOS_DIR}"
mkdir -p "${RESOURCES_DIR}"

# 4. Move the executable and resources
mv "${APP_NAME}" "${MACOS_DIR}/"
for resource in "${RESOURCES[@]}"; do
    cp -R "${resource}" "${RESOURCES_DIR}/"
done

# 5. Create a basic Info.plist
echo "<?xml version=\"1.0\" encoding=\"UTF-8\"?>" > "${APP_BUNDLE}/Contents/Info.plist"
echo "<!DOCTYPE plist PUBLIC \"-//Apple//DTD PLIST 1.0//EN\" \"http://www.apple.com/DTDs/PropertyList-1.0.dtd\">" >> "${APP_BUNDLE}/Contents/Info.plist"
echo "<plist version=\"1.0\">" >> "${APP_BUNDLE}/Contents/Info.plist"
echo "<dict>" >> "${APP_BUNDLE}/Contents/Info.plist"
echo "    <key>CFBundleExecutable</key>" >> "${APP_BUNDLE}/Contents/Info.plist"
echo "    <string>${APP_NAME}</string>" >> "${APP_BUNDLE}/Contents/Info.plist"
echo "    <key>CFBundleIdentifier</key>" >> "${APP_BUNDLE}/Contents/Info.plist"
echo "    <string>com.example.${APP_NAME}</string>" >> "${APP_BUNDLE}/Contents/Info.plist"
echo "    <key>CFBundleName</key>" >> "${APP_BUNDLE}/Contents/Info.plist"
echo "    <string>${APP_NAME}</string>" >> "${APP_BUNDLE}/Contents/Info.plist"
echo "    <key>CFBundlePackageType</key>" >> "${APP_BUNDLE}/Contents/Info.plist"
echo "    <string>APPL</string>" >> "${APP_BUNDLE}/Contents/Info.plist"
echo "</dict>" >> "${APP_BUNDLE}/Contents/Info.plist"
echo "</plist>" >> "${APP_BUNDLE}/Contents/Info.plist"

mkdir -p "${DEPLOY_DIR}"
tar -czf "${DEPLOY_DIR}/${APP_NAME}.app.tar.gz" "${APP_BUNDLE}"

# 6. Clean up
rm -rf "${APP_BUNDLE}"

echo "\nBuild complete!"
echo "The app bundle has been created and compressed into ${DEPLOY_DIR}/${APP_NAME}.app.tar.gz"
echo "Download this file and extract it on your macOS machine."
