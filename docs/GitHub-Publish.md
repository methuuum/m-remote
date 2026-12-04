# Publish M Remote

1. Create a new repository named `m-remote` under `methuuum`. Select visibility deliberately. Leave it empty if uploading the entire project.
2. Upload the extracted project files, including `.github/workflows/build.yml`. Git is recommended to preserve hidden directories and binary icon resources.
3. Push to `main`. In Actions, select **Build M Remote** and **Run workflow**. Enable **Publish v0.2.0 to Releases** to publish the initial release after both builds succeed.
4. Check both build jobs and the release assets. Verify checksums before use. The EXE is portable and unsigned; the APK is a debug test build.
5. For later versions, update version metadata and README, then push a matching `v*` tag.

Only use the preview on a trusted private LAN. Do not forward the host port to the internet.
