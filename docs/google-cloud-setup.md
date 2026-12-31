# Google Cloud setup for the project owner

Users do not need this page. It tells the owner how to give SessionBridge its Google client. The design is in [google-drive-design.md](google-drive-design.md).

**Before you start:** the client ID is permanent. With the `drive.file` permission, a new client ID cannot see backups that an old one made. Use one project and one client for all builds.

## 1. Create the client

1. Open the [Google Cloud console](https://console.cloud.google.com/) and create a project. Do not link a billing account.
2. Enable the **Google Drive API**.
3. Open **Google Auth Platform**. Set the app name, the support email and the audience **External**.
4. Under **Data access**, add one scope: `https://www.googleapis.com/auth/drive.file`.
5. Under **Audience**, add your own account as a test user.
6. Under **Clients**, create a client of type **Desktop app**. Download the JSON file.

## 2. Test it on your computer

1. Save the JSON file as `google-client.json` in the SessionBridge config folder. On Linux this is `~/.config/sessionbridge/`. On Windows it is `%APPDATA%\sessionbridge\`.
2. Do not commit this file. Google's API terms do not permit credentials in open source projects.
3. Run the test. It asks you to sign in two times. Use the same account.

```sh
SB_GOOGLE_CLIENT_DIR=~/.config/sessionbridge go test -tags google -run TestRealGoogle -v -timeout 15m ./internal/gdrive
```

The test answers the open questions of the design. The most important one: a second sign-in sees the folder that the first one made. If this fails, stop. The design does not work without it.

4. Then test by hand on two real computers: back up on Windows, restore on Linux, and the other way around.

While the app is in **Testing** status, each sign-in stops after 7 days. This is normal.

## 3. Release

1. In the GitHub repository, add the Actions secrets `GOOGLE_CLIENT_ID` and `GOOGLE_CLIENT_SECRET`. The next release build then contains the client. Without them, a release build shows Google Drive as not available.
2. Publish a home page and a privacy policy on a domain that you own. Verify the domain in Google Search Console with the same Google account.
3. The privacy policy must say what the app does with Google data. For SessionBridge: it stores encrypted backups in the user's own Drive, it reads only its own files, and it sends nothing to the owner.
4. Enter both addresses under **Branding**, and submit the brand verification.
5. Under **Audience**, change the status to **In production**.

Builds from a git clone do not contain the client. They need the `google-client.json` file from step 2.

## Before you announce it

- The in-app updater checks a checksum, but not who built the release. An update can read tokens and passphrases. Decide how to close this gap first. See section 9 of the design.
- Look at the API quota page of the project after the first week.
