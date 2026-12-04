# Changelog

All notable changes to BudMinder are documented in this file. Versions before
1.0.0 are releases of [Isley](https://github.com/dwot/isley), the project
BudMinder is based on.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and releases are numbered MAJOR.MINOR (2.0, 2.1) from 2.0 on; earlier releases
used three parts.

## Maintainer notes

- Edit the `[Unreleased]` section as part of each dev-branch commit that lands
  a user-visible change. One-liners are fine; the idea is "describe it while
  the context is fresh," not "write perfect prose."
- When cutting a release, run `scripts/cut-release.sh X.Y` on a
  `release/vX.Y` branch. The script renames `[Unreleased]` to
  `[X.Y] - YYYY-MM-DD` and seeds a fresh empty `[Unreleased]` block. The
  release's Git tag is `vX.Y.0`, because programs before 2.0 only read
  three-part tags.
- The GitHub release workflow extracts the matching version's section from
  this file and uses it as the release body. Keep the headings exact.
- Historical releases prior to `0.1.42` are catalogued on GitHub Releases;
  they predate this file and were generated from commit logs.

## [Unreleased]

## [2.10] - 2026-12-04

### Added

- Grow setup: **Record sensor readings**, a switch in each zone's **Edit Zone** window. Turn it off while a zone is empty, and BudMinder stops saving that zone's sensor readings and gives it no climate or offline-sensor alerts. Readings already saved are kept. Sensors with a sensor alert keep recording. Recording turns back on by itself when a plant is added to the zone or moved into it. The **Move to Drying** and **Move to Curing** windows offer to stop recording a zone when its last plant leaves. The Sensors page shows which zones are not recording, with a **Turn on recording** button.

### Changed

- Plants: the **Move to Drying** and **Move to Curing** windows ask where the plant will dry or cure. Choosing another tent or zone moves the plant there, and BudMinder checks that zone's climate sensors against the Drying or Curing limits instead of the grow tent's.
- Settings > Grow setup: **Curing** has its own row of limits on the **Temperature** and **Humidity** tabs. Before, curing plants used the Drying limits. After the update, Curing starts with your Drying values. The **VPD** tab shows Drying and Curing in one row with links to the Temperature and Humidity tabs, because BudMinder does not check VPD during these stages.

### Fixed

- Clicking the **Tent or zone**, **Strain** or **Breeder** box on the plant and strain forms lists every choice, with the current one first. Before, it showed only the current choice.
- A plant page's previous and next arrows step only through plants in the same Plants tab (Growing, Harvested or Dead). Before, the next plant after a drying plant could be a dead one.
- Smoke reports: a **Botanical** PDF export now usually keeps the one-page layout of the PNG, with a slightly shorter cover photo. Before, many reports split across two pages, with page 1 mostly taken up by the cover photo. Reports with very long notes still use two pages.

## [2.9] - 2026-11-26

### Added

- Sensors: **Export readings** on the Environment page saves sensor readings as a CSV or Excel file, with every reading or the average, lowest and highest for each 15 minutes, 30 minutes, hour or day.
- Plants: the photo viewer can zoom up to 300%. Scroll, double-click, pinch or double-tap to zoom, then drag to move around the photo. The zoom buttons sit under the photo, and **Delete photo** moved to the far right, away from the thumbnails.
- Smoke reports: **Export** saves a report as a one-page, magazine-style layout in one of two styles, **Humidor** or **Botanical**, as a PNG image for sharing or a PDF for printing. Long notes continue on a second page, and PDF pages leave room for a three-hole punch.

### Changed

- Smoke reports for a plant started from a clone say **Clone to harvest** instead of **Germination to harvest**.
- A smoke report's buttons moved to the top right, beside the breadcrumb: **Edit**, **Export** and a **⋯** menu with **New report for** and **Delete**.
- The **Today** page now shows a zone without growing plants, such as a curing box, when one of its sensors has **Home page (tent summary)** checked in **Manage sensors**. The zone appears as a single bar with its readings.

### Fixed

- The **Edit sensor** window now explains when its **Unit** box differs from the unit BudMinder shows readings in, for example a sensor that sends °C while **Measurement units** is set to Imperial.

## [2.8] - 2026-11-17

### Added

- **Tools** in the top menu, starting with a **VPD chart**. It shows the leaf VPD for each air temperature and humidity, colored by common ranges for Seedling, Veg and Flower. Choose a zone to mark its current temperature and humidity, and try a different leaf temperature offset.

### Changed

- With **Watering** or **Feeding** turned off in **Needs attention settings** on the Today page, the Plants and Today pages no longer show the matching day tags. The **Water** and **Feed** buttons still show.
- The **Lights on** lightbulb on the Today page is now bright yellow.
- In **Settings > Grow setup**, new installs now start with a **Seedling** VPD Target of 0.7 kPa instead of 0.8. Existing installs keep their current Targets.

### Fixed

- The light reading from AC Infinity's CO2 sensor now shows 0-100%. It showed 0-10 before. After the update, BudMinder converts its past readings, any sensor alert on it and any **Light check** that uses it, and sets its unit to **%** if the unit was empty or "on/off".
- After Home Assistant was connected under **Settings > Integrations**, **Settings > Alerts** still said "Home Assistant is not connected" until the page was reloaded. It now updates right away.

## [2.7] - 2026-11-14

### Changed

- A zone with plants and sensors but no climate sensors chosen in **Edit Zone** gets no climate alerts. BudMinder now shows an amber warning for such a zone on **Climate targets and limits**, in **Edit Zone**, on **Settings > Alerts** and in the Today page's **Needs attention** list. **Choose sensors** opens that zone's **Edit Zone** window at its climate sensors.
- The raw AC Infinity data under **Manage sensors** > **Troubleshooting** now always has personal details removed, including sign-in tokens, user IDs and IP addresses. The **Hide personal details** checkbox is gone.

## [2.6] - 2026-11-13

### Fixed

- With **Watering** or **Feeding** turned off in **Needs attention settings** on the Today page, the matching day tags on the Plants and Today pages no longer turn yellow or red. The tags are gray and still show the days since the last watering or feeding.
- Demo: clicking a sample alert under **Recent alerts** opened an empty chart. Each sample alert now opens a chart with its readings. Normal installs were not affected.

## [2.5] - 2026-11-12

### Added

- **Integration problem** alerts: when AC Infinity or Vivosun refuses BudMinder's sign-in, Home Assistant refuses its access token, or an integration does not respond for 15 minutes, BudMinder sends an alert notification. For a refused sign-in or token, it says where to fix it. A reminder is sent every 6 hours, and an all-clear once the integration has worked for 30 minutes. They are listed under **Recent alerts** with the other alerts.
- More ways to receive alert notifications: **Pushover**, the **Home Assistant app**, **ntfy**, **Discord** and a general **webhook** (JSON for Node-RED, n8n and similar), next to email in **Settings > Alerts > Notification methods**. Each notification goes through every method that is on. With **Wake me up**, Pushover, the Home Assistant app and ntfy (Android only) sound even when the phone is muted or on Do Not Disturb, with setup steps for Android and iPhone and a **Send in 30 seconds** test. Tokens and webhook URLs are stored encrypted and left out of backups. If one method fails, only that method is tried again.
- **Settings > Phone & tablet**: scan a code with your phone's camera to open BudMinder, copy or change the BudMinder address, add BudMinder to your home screen on Android and iPhone, and see what to check when a phone cannot connect.
- **Needs attention settings** on the Today page (the **Settings** link next to **Needs attention**): choose which reminders the list shows, and after how many days watering, feeding and photos are due. The Watering and Feeding days also set the tag colors on the Plants page. Click **×** on a line to hide it until tomorrow, or until something changes, such as the plant being watered. Hidden lines are listed under **Hidden**, where **Show again** brings them back.
- **Repeating tasks**, the second tab of the same window: add tasks such as refilling a reservoir or emptying a dehumidifier, and choose how often each repeats and which tents it is for. A task shows on the list when it is due, and **Done** restarts the count. A built-in **Burp curing jars** task, off by default, reminds you to burp the jars of plants in the Curing stage.
- A new **Top Dress** activity for logging top dressing in a plant's notebook. Write what you added in the note. If you already have an activity named like Top dressing, BudMinder does not add a second one.

### Changed

- The **BudMinder address** used for links in alert notifications now has its own field below the list of notification methods. Recent alerts shows **Sent** and **Sending failed** instead of **Emailed** and **Email failed**.
- Every active alert in **Recent alerts** now has a red stripe on its left edge, whatever the alert type.

### Fixed

- The Today and Plants pages now count days in the time zone chosen in **Settings > General** instead of the server's time zone. On a server set to UTC, a plant watered earlier the same day could show as watered yesterday.


## [2.4] - 2026-11-08

### Added

- Vivosun sensors (Beta): sign in with your Vivosun app account in **Settings > Integrations > Vivosun**, then use **Scan Vivosun** on **Manage sensors** to add your devices' sensors to a tent. BudMinder never changes a device's settings. A scan lists temperature, humidity and VPD, plus CO₂, root temperature, water temperature and water level on devices that measure them. To add equipment such as lights, fans, USB ports and outlets, or the VCure's compressor, humidifier and heater, check **Show equipment** in the scan. Equipment levels are charted on the **Environment** page like AC Infinity ports. Tested only with the VCure C80 so far.
- A **Troubleshooting** card at the bottom of **Manage sensors** replaces the raw AC Infinity data link. **View raw data** next to AC Infinity or Vivosun shows what that service's servers send, and **Download** saves it as a file to email for support.

## [2.3] - 2026-11-07

### Added

- **Recent alerts** in **Settings > Alerts** now shows the reading when each alert started, the highest or lowest reading while it was active, and the limit. If the limit changed during the alert, for example when the lights turned off, each limit is listed. **Zone** and **Type** filters appear when the list has more than one zone or type.
- Click an alert in **Recent alerts** to open the **Sensors** page at the time of the alert. On the sensor's chart, shading marks when the alert was active, labels say when and why it started and ended, and a dashed line shows the limit. If the limit changed during the alert, each value has a label that says why, for example **High limit 72 °F with lights off**.

### Changed

- Sensor alert titles name the zone, for example **CO2 high in 3x3 ACI Tent** instead of **CO2 at or above your limit**. Alert emails use the new titles as their subject.

- The **Freebie** switch on Add strain and Edit strain lines up with the **Pack price** box next to it. Switches have the same border as text boxes, and price boxes no longer have up and down arrows.

## [2.2] - 2026-11-04

### Added

- Seed Vault pack prices: enter a **Pack price** and mark a pack as a **Freebie** when you add seeds, restock or edit a strain. Each pack shows on the strain's card with its price and the date it was added, and the list view adds a Pack price column and sort options. A line of totals above the strains on the Seed Vault tab shows the cost and value of the seeds you have left, so both go down as you use seeds. Freebies count toward value only. On each strain's page, the Seed Vault card lists the strain's packs and the cost and value of the seeds you have left.
- Lineage: when StrainCompass is turned on, the parent strain list on Edit strain also shows StrainCompass names as you type, after your own strains and with the breeders that offer them. Picking one fills in the name only and imports nothing.
- Strain names you type get a capital letter at the start of each word (*hazy donkey* becomes *Hazy Donkey*), with common abbreviations such as OG in capitals. This applies to lineage parents, **Enter manually** on the Strains page, and the Add strain and Edit strain pages. Words you typed with a capital letter stay as they are, and names you have already saved are not changed.
- Add strain now has the **Cannabinoids and effects** card. On Add strain and Edit strain, you pick effects, flavors, terpenes and what the strain may help with from lists of common names, sorted A to Z in your language. Type any name that is not listed in the **Other** box.

### Changed

- Sensor alert emails now explain how to change the alert's value if the reading is normal, like climate alert emails already do for their limits.
- Help for Alerts: a note under the Beta note says the default Targets and limits are a starting point, and the examples section is now **Example scenarios**, with clearer wording.
- Strains: **Enter manually** after a StrainCompass search with no results starts with the name you searched for, and **Find on StrainCompass** opens with the cursor in the search box.
- Add strain and Edit strain: the THC, CBD, CBN and CBG boxes are smaller and share one line.
- Strain page: on the **Effects & terpenes** card, names from the lists show in your language. The card says *from StrainCompass* only for strains imported from StrainCompass.
- Smoke reports: the lists of choices on the report form are sorted A to Z in your language.

### Fixed

- Strain descriptions: lines that start with spaces (common in pasted text) showed as a gray code box with a scroll bar. They now show as normal text, as in Preview. The Heading button now always starts the heading at the beginning of the line.
- Strains: in **Enter manually**, the Breeder field showed a plain list of your breeders. It now suggests matching breeders as you type, and you can type a new one.

## [2.1] - 2026-11-02

### Fixed

- Windows, macOS and Linux: after **Update now** from 1.5.x to 2.0, the update window warned that BudMinder had not restarted, even though 2.0 was already running. The window now reloads the page when the new version starts. Updating from 2.0 to 2.1 still shows the old warning once. The update is installed, so reload the page.

## [2.0] - 2026-11-02

### Added

- **Alert notifications** (Beta) by email, in Settings > Alerts. BudMinder sends an alert notification when a climate reading reaches a Low or High limit for 15 consecutive minutes, when lights turn on or off outside the scheduled time, when a sensor reaches a value you choose, or when sensors send no readings for 15 minutes. A reminder is sent every 6 hours until the problem ends, followed by one all-clear. Alerts that start together arrive in one email. Email is off until you turn it on. Alerts are always listed under Recent alerts, where you can clear ended alerts and restore them.
- **Sensor alerts** (Beta) in Settings > Alerts: BudMinder sends an alert notification when any sensor, such as CO2 or a water tank level, stays at or past a value you choose for 15 consecutive minutes. You set the value in the sensor's own unit. Each Sensor alert has its own on/off switch and is included in backups.
- **Light check** (Beta) in Edit Zone: BudMinder sends an alert notification when lights turn on or off outside the scheduled time for 15 consecutive minutes. If lights switch about an hour off schedule three days in a row, BudMinder sends one notification. The usual cause is a controller's clock. Edit Zone shows these problems and the times the light sensor saw.
- **Zone status** in Settings > Alerts: each zone's current readings, limits and alerts, and the status of its lights and sensors.
- Settings > Grow setup > **Climate targets and limits**: set Low, Target and High for VPD, temperature and humidity in each stage. You can also set separate lights-off values and split Flower into Stretch, Full bloom and Ripening, with weeks you can adjust. Temperature and humidity start with wide limits for each stage. VPD starts with Targets and no limits, so BudMinder sends no VPD alert notification until you set a limit. On the Home and Environment pages, a reading shows green near the Target, amber between the Target and a limit, and red when it reaches a limit. Each stage row shows which zones are in that stage. A bar under the rows shows where a zone's current reading falls. If you changed a stage's VPD low and high values in an earlier version, they become its Low and High limits, with the default Target. Stages you never changed start with a Target and no limits.
- Edit Zone: a **light schedule** per stage (lights-on and lights-off times, or No schedule for outdoor zones), an optional **light check** sensor that shows whether the lights match the schedule, **Plant stage** (which plant's stage the zone follows when plants are in different stages), and **climate sensors** (temperature, humidity, and VPD from a sensor or calculated). The Zones list shows each zone's light schedule and what it is doing now.
- Settings > Alerts with email settings: mail server, port, security (STARTTLS, SSL/TLS or none), sign-in, sender and recipients, and **Send test email**, which shows the mail server's answer if sending fails, with advice for common problems (wrong or missing app password, security not matching the port, Microsoft refusing passwords). **Provider** fills in the server, port and security for Gmail, Outlook.com/Microsoft 365, Yahoo, AOL, iCloud, Fastmail and Zoho, with a tip on app passwords. The mail password is stored encrypted (the key stays in the data folder as `budminder.key`, never in the database or backups), is never shown again, is left out of backups and the database download, and is kept through a restore.
- **What's new** card after an upgrade: new features, other changes and bug fixes for each release you skipped, newest first, once, on the first page after signing in. New installs get the tour instead.
- Lists, grids and photo strips load small copies of plant and smoke report photos instead of the full-size files, which makes those pages much faster. A copy is made the first time a photo is shown and kept in the data folder. Full-size views still show the original.
- Deleting a plant offers to delete its photo files from the uploads folder as well (unchecked by default).
- Compress existing photos: **Restore original photos** puts the originals from the backup copy back in place of the compressed photos (for 7 days after the run), so they can be compressed again later. The finished run also shows the backup's size.

### Changed

- Version numbers now have two parts: this release is 2.0 and the next is 2.1. The Docker image tag is `2.0`; `latest` works as before.
- Settings > Grow setup: the Climate targets and limits card replaces the "VPD targets by stage" card and sits directly below Zones.
- Time zones chosen in Settings > General now work on Windows PCs without Go's time zone files (they were ignored before, so times followed the PC's own zone).
- Sign in and setup: a sprout divider at the top of the card replaces the green tile, matching the "Open on your phone" window; the title and welcome line are centered.
- New look for the sign-in, setup, Account, Add/Edit plant and Add/Edit strain pages (including the import review page): grouped cards, an "On this page" menu on the strain pages, Seed/Clone and Photoperiod/Autoflower choices, a seed stepper, Write/Preview for the description, and Help, language and theme links under the sign-in card. Settings > Account now sits inside the Settings frame.
- Plant page timeline: the stage a growing plant is in shows its day number, counting the day it entered the stage as Day 1 (e.g. "Flower Day 13"), matching the week shown above it. Finished stages still show how many days they lasted.
- Add plant shows a live summary and how many seeds the strain has left after adding the plant.
- Add strain points to the StrainCompass search when StrainCompass is turned on.
- The wrong-password message on the sign-in page is translated; "Remember me" now reads "Keep me signed in on this device".
- Add/Edit activity type: the Watering and Feeding choices sit under a **Counts as** heading with a line explaining that they update the plant's last watered or last fed date (e.g. Feeding for a foliar feed).
- Compress existing photos: the tip recommending a full backup moved from the Existing photos row into the confirm window, under the backup option, which now says it covers plant photos only.

### Fixed

- Windows and macOS: camera snapshots could be opened without signing in by changing the capitalization of the folder name in the address. They now always need a sign-in or guest access.
- PostgreSQL: a server set to a local time zone no longer shifts new sensor readings. They are now saved in UTC, as charts and alerts expect; readings saved earlier keep their old times.
- PostgreSQL: passwords with spaces, quotes or backslashes, an empty password, and database names with capitals or hyphens work in the connection and startup maintenance.
- Settings no longer says "saved" when the save failed, and the server refuses a polling interval outside 15-300 seconds.
- A failed restore puts back the sensor-data indexes it removed.
- SQLite: readings restored from a JSON backup keep the database's own time format, so charts around the restore day sort correctly.
- Sensor readings sent during a restore are turned away (503, try again in 60 seconds) instead of colliding with the restored data.
- SQLite: the old-data cleanup and the backup's "last N days" filter cut off at the right time instead of being off by your timezone offset.
- First-run setup saves the password before the username, so a failed save can't leave an account without a password.
- SQLite: a save no longer fails at once with "database is locked" when a background write lands at the same moment; PostgreSQL: seed-count changes made at the same time are no longer lost.
- More than 10 wrong API keys a minute from one address are refused before the slow key check.
- Signed-out guests see only visible camera streams, and never their addresses.
- Camera user names, passwords and address parameters are kept out of the log.
- An upload without a valid security token is refused before the file is read, instead of after.
- Uploaded plant photos are saved with the extension of their real image type, not the name they were sent with.
- Strain lookups wait at most 8 seconds when CannaDB or StrainCompass asks BudMinder to retry later.
- Saving a strain with a breeder deleted in another tab is refused instead of hiding the strain from the lists.
- The backup taken before **Update now** works when the install folder's name contains `#` or `%`.
- Linux: a relative folder typed at the install prompt goes under your home folder; a `%` in the install path no longer breaks the menu icon; **Stop BudMinder** on a busy copy can be retried.
- An install that has always run from another folder keeps using it when that folder has its photos (PostgreSQL installs have no database file there).
- The plant page and the Plants list count a plant's days by calendar day on SQLite as on PostgreSQL (a plant started yesterday afternoon is on day 2 all day today).
- A smoke report's **Also add to my Strains** links to a StrainCompass strain you already have instead of renaming it and overwriting its description.
- Smoke report form: a new photo made the main one shows first.
- The plant page's stage date editor and Settings' VPD range and zone edits show why a save was refused instead of looking saved.
- Strain description preview: quotes in a link can't add to the link, and only web links are made clickable.
- Demo: one IPv6 network (/64) counts as one visitor for the limit on new demo copies.
- The built-in activity types (Water, Feed, Note, Height) and the Height metric keep their names, and Water/Feed their watering/feeding settings; they can't be deleted, and no other activity type can be renamed to one of their names. Icon, color, measurements and unit can still be changed.
- Going Back to the Plants list from a plant page shows the plant's latest stage and activities instead of the copy from before.
- A plant without photos no longer writes an error to the log each time its page opens.

## [1.5.10] - 2026-10-27

### Added

- Settings → Photos: keep photos as uploaded (the default) or compress new plant photos at a chosen JPEG quality (75 recommended). Pixel size, orientation and color profile are kept, and a photo is only replaced when that saves at least 10%.
- Compare photo quality: a full-window page that switches between the original and the compressed copy of one of your photos (or a sample photo) at each quality, with real file sizes, zoom and "Use quality NN".
- Compress existing photos: compresses plant photos already in BudMinder in the background, one at a time, with an optional backup of the originals that is deleted after 7 days. A line under the top menu shows the progress; a run stopped or interrupted by closing BudMinder waits as Paused until you resume it. The Existing photos row recommends a full backup with images first, with a link to Backup & data.

### Changed

- A zone can only be deleted once it's empty. If it still has plants, sensors or cameras, Settings says how many and keeps the zone; deleting it used to delete all of them with their history.
- Restoring a backup always restores the sensor history it contains. The "Skip sensor data" switch (SQLite) is gone: it was a workaround for slow imports, which were fixed in 1.0.1.

### Fixed

- Linux: **Update now** restarts the new version instead of the old one (`budminder.old`).
- Hourly sensor averages older than about a day were rebuilt from only the last few minutes of each hour, so long charts showed wrong lows, highs and averages. New hours are now kept whole, and on the first start after updating, every hour that still has its raw readings is rebuilt from them.
- Clearing a plant's start date on Edit plant could break the Plants page, Home, the notebook and exports for every plant (SQLite). A start date is now required and checked.
- PostgreSQL: the plant page, the Plants list and Home were empty, and Manage sensors showed no sensors and couldn't save them. Switching from SQLite to PostgreSQL also works again for installs with sensors.
- Changing the password now also signs other browsers out of BudMinder's background requests (deletes, settings, backups, updates), not only its pages.
- **Upload SQLite database** no longer breaks every page until BudMinder is restarted; an upload from an older version is updated as it's restored.
- Adding or editing a camera stream in Settings works again (it always failed), and a failed edit now says so.
- Edit plant refuses a blank "New zone" name, and a plant that already has no zone no longer hides every growing plant.
- PostgreSQL: **Add to my Strains** on a smoke report works again.
- The SQLite database download includes the latest changes (some could still be waiting in the `-wal` file).
- Restoring a backup clears the hourly chart data, which is then rebuilt from the restored readings, so long charts no longer show the old data.
- The AC Infinity token is no longer written to the log when its server can't be reached.
- The graph's custom date range takes in the whole end day (a one-day range was empty), using the Settings timezone.
- VPD stops when its temperature or humidity sensor stops reporting, so it shows as not reporting too.
- Backups and the database download leave out the key that signs sign-in cookies, so a backup can't be used to sign in to the live install. After restoring a new backup you may need to sign in again once.
- Camera snapshots need a sign-in; in guest mode, guests see only cameras marked visible. They were public under `/uploads`.
- A plant's start date no longer moves by a day on each save when the Settings timezone differs from the server's.
- A strain your plants use can't be deleted (it used to hide those plants on SQLite); a deleted strain's lineage, effects, flavors, terpenes and medical uses go with it.
- Re-importing a strain saved under another breeder name keeps its seed count, location and type.
- Switching from SQLite to PostgreSQL now copies day notes, smoke reports (with tags and photos) and hourly sensor history, and keeps your settings and activities instead of the defaults.
- Windows: **Start with Windows** keeps working after the BudMinder folder is moved.

## [1.5.9] - 2026-10-26

### Changed

- Windows: the program file has BudMinder's leaf icon, and its name and version show in Explorer and in the file's Properties.
- Windows: the problem windows (BudMinder couldn't start, port in use, an older BudMinder still running) have a **Get help** link and no longer print long folder paths.
- BudMinder now warns when it runs from **Dropbox**, **Google Drive**, **iCloud Drive** or **Box**, not only OneDrive, and says why: syncing apps copy the database while BudMinder is writing to it, which can damage it. On first start it offers to move itself to a safe folder, as it already did for Downloads and OneDrive.

### Fixed

- A browser that BudMinder opened passed BudMinder's own `BUDMINDER_*` settings on to anything started from it later. A BudMinder download opened from that browser's download list could then skip the update question and start empty. The browser, File Explorer and the firewall settings now start without them.
- Windows: after updating from a double-clicked download, the download kept running in the background as long as BudMinder did, so it couldn't be deleted as the welcome window suggests. It now starts the updated BudMinder and closes.

## [1.5.8] - 2026-10-26

### Added

- Windows: a BudMinder welcome window replaces the black console window. It opens BudMinder in your browser, lets you choose whether to put a BudMinder icon on the desktop, shows where your data is kept and explains the icon by the clock. Closing it doesn't stop BudMinder: the window shrinks into the icon by the clock, and the first time a Windows notification says where BudMinder went.
- Windows: problems while starting are explained in a window with what to do next, instead of the program quietly closing. If an older BudMinder is still running, you can stop it and start the new one; if another program uses BudMinder's port, BudMinder can use another one and remembers it.

### Changed

- Windows: the BudMinder icon goes in the Start menu always and on the desktop only if you keep that box ticked. Updating from a double-clicked download asks in a BudMinder window.
- Windows: double-clicking the program while the same BudMinder is already running just opens it.

## [1.5.7] - 2026-10-26

### Added

- Windows: a BudMinder icon by the clock while BudMinder runs. Click it to open BudMinder; right-click it for **Open on your phone…**, **Copy phone address**, **Open BudMinder folder**, **Start with Windows** and **Stop BudMinder**. When a new version is out, the icon gets an amber frame and the menu shows **Update to …**. New icons can hide behind the **^** arrow next to the clock: drag BudMinder onto the taskbar to keep it in view.
- **Open on your phone…** shows a code to scan with your phone's camera, plus help when the phone can't connect, including an **Allow through firewall** button (BudMinder is allowed on private networks only).
- **Start with Windows** starts BudMinder in the background when you sign in to Windows, so your sensors keep recording.
- Help: **Starting and stopping BudMinder** (every system, Docker and Unraid included), and a Troubleshooting entry for when your phone can't open BudMinder.

### Changed

- Signing in takes you back to the page you were trying to open, instead of always to Today.

## [1.5.6] - 2026-10-24

### Added

- A new install starts with **Create your account**: you choose your own username and password. There's no default sign-in any more (it was admin / budminder). An existing install still on that default gets the same page once.
- Settings → **Account**: change your username and/or password. Your current password is needed to save.

### Fixed

- Test runs and copies started with a custom database file (BUDMINDER_DB_FILE) no longer make desktop and Start menu icons or take over the install note.

## [1.5.5] - 2026-10-24

### Changed

- The new-release notice is now an amber **Update available** pill next to the BudMinder logo (was **New release** among the menu items, too easy to mistake for one). It shows "Update" on phones.
- README: closing the browser doesn't stop BudMinder (all systems), and on a Mac, start it the same way each time.

### Fixed

- Unraid never showed "update ready" for BudMinder. The image is now published in the classic Docker format that Unraid's update check reads (GitHub's registry wouldn't hand it the newer format). Also, `latest` now only changes with releases; uploads between releases publish `edge`.

## [1.5.4] - 2026-10-23

### Added

- README: **Using BudMinder away from home**, with Tailscale step by step, and why not to forward a port.

### Changed

- A second copy of BudMinder (a test, a USB stick) no longer takes over the icons and the install note while your install is still there. Its welcome box says which copy the icons open.
- Strains: each group has its own color everywhere. Effects blue, terpenes amber, flavors pink (were orange, too close to terpenes), may help with teal (was blue, like effects). The edit form's chips, which were all gray, use the same colors.

### Fixed

- Windows: the welcome box showed `←[32m` codes around it in the classic console window. Colors are now switched on, or left out when that isn't possible.
- The welcome box's "From your phone" address could be a virtual adapter's (WSL, Hyper-V, Docker) that a phone can't reach. It's now the address the computer uses on the home network.

## [1.5.3] - 2026-10-23

### Added

- New releases: **New release** appears in the top menu when a new version is out, with what's new. The downloadable programs can **Update now**: BudMinder backs up the database, installs the new version and restarts by itself. Docker installs are told how to update. Settings → Updates turns the check off.
- The version an update replaces stays next to the program (`.old`) until the next update, and the database is backed up as one file in `data/backups`, so going back is a rename and a file swap. The README explains how.
- Updating from a download: double-click a newer download (for example in Downloads) and BudMinder offers to update your existing install, wherever it is. It stops BudMinder, backs up the database, swaps the program and starts it again; afterwards the download can be deleted. An older or the same download just opens your BudMinder. BudMinder remembers its folder in a small note: `%AppData%\BudMinder\home.txt` (Windows), `~/.config/budminder/home` (Linux), `~/Library/Application Support/BudMinder/home` (macOS).
- Downloadable programs: a welcome box when BudMinder is ready (where to open it, the first sign-in), and icons: desktop and app menu on Linux, desktop and Start menu on Windows, plus **Stop BudMinder**.
- Windows and Linux: started from Downloads or OneDrive, BudMinder offers to set itself up in a folder of its own.

### Changed

- Today, on a new install: start with **Add your first strain** and **Take the tour** instead of Add plant.
- Add Plant: "Decrease seed count by 1" shows only for a strain with seeds in the Seed Vault.
- The footer moved into Help (Welcome → About), with the license.
- Clearer Seed Vault messages when it's empty.
- Tour wording for adding a strain and starting a grow.
- README: Docker (preferred) or a download for Windows, macOS or Linux, with step-by-step guides and a note that the program is portable.


### Deprecated

### Removed

### Security

## [1.5.2] - 2026-10-22

### Added
- **README:** step-by-step install guides for Linux and macOS: which file to
  download, starting and stopping, a shortcut installed from the browser,
  starting with the computer, and updating.

### Fixed
- **The downloadable programs keep their data next to them.** Started from a
  terminal in another folder, a shortcut, or a double-click in macOS Finder,
  BudMinder used to make new, empty `data` and `uploads` folders wherever it
  was started. It now always runs in its own folder. An install that has
  always kept its data elsewhere keeps using it, and Docker is unaffected.

## [1.5.1] - 2026-10-22

### Changed
- **Plants, Harvested:** each plant shows the date it was harvested (the day it
  moved to Drying), and the list can be sorted by harvest date, newest or
  oldest first. The sort menu now only offers what fits each tab.
- **README:** every picture has a magnifying-glass badge and opens the
  full-size screenshot.

### Fixed
- **Strain lineage:** parent strains carried over from older data could be
  split at a bracket, like "(Creme de la Chem" and "Mango Smile)", and their
  StrainCompass search found nothing. They are now rejoined into one parent
  when BudMinder starts and after a restore, and the search link ignores
  brackets.
- **Backup & data:** removed an outdated warning that restoring sensor data
  into SQLite is very slow; restores have been fast since 1.0.1.

## [1.5.0] - 2026-10-22

### Added
- **A short guided tour for new users.** Four tips (Strains, Stage track,
  Notebook, Sensors) with pictures whose lines fill in one at a time, a ring
  around the spot each line describes, and short clips that play one step at
  a time. A new install is asked once on Today whether it wants the tour;
  existing installs are never asked. Take it again any time, or jump to one
  tip, from the new "Take the tour" card on Help's Welcome page or the link at
  the top of Help's side menu. In English, German, Spanish and French.
- **The live demo offers the tour** to each visitor once, on Today. The answer
  stays in the visitor's browser.

### Changed
- **Demo: the Plants list opens "Oldest first"**, so the two showcase plants
  are at the top. Visitors can still pick another sort.
- **README:** links the live demo and mentions the tour.

### Fixed
- **Settings:** the Integrations section's description now mentions Home
  Assistant.

## [1.4.0] - 2026-10-21

### Changed
- **Demo mode keeps its grow at the same point.** Once a day the demo moves its
  plant, notebook, photo, seed and smoke report dates forward by the days that
  passed, so visitors always see the same stage of the grow ("Day 76, watered
  yesterday") without the data ever needing a refresh.
- **Feeding no longer asks for a water amount.** The feed's details go in the
  day's note. An activity that is both watering and feeding still asks, and
  amounts already recorded stay and can still be edited.
- **Demo: visitors can type notes** (up to 500 characters) instead of picking
  from sample notes, since each visitor works in a private copy; changes are
  limited to 15 a minute per visitor, and the banner says that changes reset
  after an hour of inactivity.

### Fixed
- **Plant page: ticking Water and Feed showed two "Water amount" boxes.** Each
  measurement now appears once, as on the Today page.

### Security
- **Photos no longer carry hidden location data.** Every photo BudMinder takes
  in (plant photos, smoke report photos, seed-pack pictures, the logo, and
  photos restored from a backup) is stored without its metadata: no GPS
  location, camera make or serial, dates, editing history or comments, and
  nothing hidden after the end of the image (such as a phone's motion photo).
  Only the color profile and the orientation are kept, and the picture itself
  is untouched. Uploads must now be complete, readable images.

## [1.3.0] - 2026-10-20

### Added
- **Demo mode** (`BUDMINDER_DEMO=1`), for running a public demo: visitors are
  signed in automatically, text comes from sample choices, uploads, exports,
  settings and integrations are off, and the server checks every change. Each
  visitor gets a private copy of the demo on their first change, erased after
  an hour idle. Off unless you turn it on (SQLite only).
- **Training and Defoliate activities** come standard, with their own icons
  and colors. Installs that already have their own training or defoliation
  activity keep theirs, without a duplicate.

### Fixed
- **Today: every quiet sensor gets a warning.** A sensor that stops reporting
  now shows in Needs attention even when it isn't set to show in the tent
  summary on the Home page. Hidden sensors still stay out.

### Security
- **Guest view can no longer create images.** With guest view on, visitors who
  weren't signed in could reach the photo-decorating action, which saves a
  new image on the server. It now needs a sign-in, like every other change.
- **Stricter page security policy.** Scripts can no longer turn text into code
  (`unsafe-eval` removed; nothing in BudMinder used it), and the policy now
  also blocks plugins, embedding BudMinder in other sites, and forms or base
  links pointing elsewhere. Found with an OWASP ZAP scan.

## [1.2.0] - 2026-10-19

### Added
- **Help manual.** A **Help** button in the top menu opens a manual inside
  BudMinder, at the section for the page you're on. Sections on the left,
  a search box, and pictures with numbered circles that match the text.
  Pictures follow the light or dark theme; click one to see it full size.
  Written in English for now.

## [1.1.0] - 2026-10-16

### Added
- **Smoke reports.** A tasting journal for flower you grew and flower you
  bought, with its own **Smoke** page in the top menu (cards or a sortable
  list).
  - Score bud quality, taste, smell and effects from 1 to 10. The overall
    score is a weighted average, and you choose the weights in Settings.
  - Pick effects, side effects, smells, tastes and bud qualities from lists,
    or type your own. Also how it was smoked, and whether you'd grow or buy
    it again.
  - From one of your plants, BudMinder fills in the strain, harvest date,
    tent, days to harvest, dry and cure time, THC, a light from the tent's
    AC Infinity ports, and what you used last time in that tent.
  - For bought flower: look the strain up in your strains or on
    StrainCompass, change anything, add the dispensary, price (price per gram
    is worked out) and batch, and optionally add the strain to your Strains.
  - Photos: upload them, give a web address (BudMinder keeps its own copy),
    or pick them from the plant's journal. The first one is the main photo.
  - Each report has a product-style page with the plant's reports over time.
    Plants show a marker with their latest score, the plant page gets a
    "Smoke" step after its stages, and a strain's page lists its reports.
  - Settings → Grow setup → Smoke reports: score weights, and switches to
    hide fields you never use.

### Fixed
- The plant page no longer logs a server error when no photo logo was ever
  uploaded (the logo list is now just empty).

## [1.0.1] - 2026-10-15

### Added
- **AC Infinity "Stay signed in".** AC Infinity logs BudMinder out from time
  to time ("Login Expired"). With this ticked in the AC Infinity sign-in
  window, BudMinder keeps your AC Infinity password, encrypted, and signs in
  again by itself when that happens, so readings keep coming. The key is
  kept in its own file in the data folder, not in the database or in
  backups. "Forget saved password" turns it off.
- **PUID / PGID** settings for the Docker image. Set both, for example 99 and
  100 on Unraid, and BudMinder's data, uploads and logs folders belong to
  that user and group, and BudMinder runs as them. Without them nothing
  changes.

### Changed
- **Add Plant now starts from your strains.** Plants get their strain from
  the Strains page, where the strain's details are looked up and your seeds
  are tracked, instead of a bare "Add New Strain" with only a name and
  breeder.
  - A note at the top of Add Plant links to the Strains page. It's a
    warning when no strains exist yet.
  - Typing a strain you haven't added says so, with a link that opens the
    Strains page already searching for it. It also suggests close matches
    for typos ("Did you mean Blue Dream?").
  - After the strain is saved, a "Back to Add Plant" button returns you with
    the strain chosen and everything you'd filled in still there.
  - Edit plant works the same way.
- **Honest connection status for AC Infinity, Ecowitt and Home Assistant.**
  Manage sensors, Settings and the Today page now show what's really
  happening: connected, sign-in expired, not responding, or no new readings
  since a given time, with the service's own message. Before, AC Infinity
  showed "Connected" whenever a token was saved, even if it had stopped
  working weeks earlier.
- **Deleting a breeder is safe now.** It used to delete every strain and plant
  from that breeder as well. Now only a breeder none of your strains use can
  be deleted. Settings → Grow setup shows how many strains use each breeder,
  and for one in use, Edit Breeder explains why Delete is off and that it can
  still be renamed.
- **Family diagram on a strain's page:** a parent that isn't in your strains
  now opens a StrainCompass search for it in a new tab, instead of an old
  "add a strain" page. Parents you have still open your own strain page, now
  with a small StrainCompass link on every strain (it used to appear only on
  strains imported from StrainCompass). With StrainCompass lookups turned off,
  those parents are shown as plain names.
- Signing in to AC Infinity now confirms it worked.
- "Are you sure?" questions use BudMinder's own dialog everywhere instead
  of the browser's plain pop-up, with a red Delete button for deletions.
- In the photo viewer and the Decorate window, Delete photo (and Decorate)
  moved below the photo, away from the close button, so it's hard to hit
  by mistake on a phone.
- In a plant's journal, the photo icon is teal instead of gray, so it no
  longer looks like the Note icon, especially in dark mode.
- Settings → Appearance no longer shows the empty "Colors" card; it comes
  back when color schemes are built.

### Fixed
- AC Infinity CO2 readings were 100 times too low (770 ppm showed as 8).
  CO2 is now read correctly and your existing CO2 history is corrected
  automatically on upgrade.
- AC Infinity refusing the saved sign-in was ignored, so readings silently
  stopped. It's now logged with AC Infinity's reason and shown as
  "Sign-in expired".
- Restoring a backup with a long sensor history is much faster (a backup
  with 1.3 million readings went from hours to under a minute).
- Backups made in Docker recorded their version as "unknown".
- The chart hint on the Environment page still mentioned zooming, which was
  removed.
- Everyone was logged out whenever BudMinder restarted unless
  `BUDMINDER_SESSION_SECRET` was set. BudMinder now makes its own key on first
  start and keeps it in its database, so logins survive restarts.
- The GitHub Release description now shows the right version's notes.
- The AC Infinity sign-in window's Password label was blank.
- Delete plant on the Edit plant page opened an empty dialog whose button
  did nothing, so the plant couldn't be deleted from there.
- Several labels were blank (Settings: breeder name, Edit breeder, Edit
  stream, Delete stream) and some messages showed internal names such as
  "api_backup_deleted" instead of a sentence. A new automatic test checks
  that every piece of text exists in all four languages.
- VPD was wrong for a temperature sensor whose unit was spelled in lower
  case ("celsius"): the temperature was read as Fahrenheit.
- Decorate's custom text boxes sat greyed out, and nothing said they only
  work after choosing "Custom" in the menu above. They now appear only when
  "Custom" is chosen, ready to type in.
- Choosing a strain or tent and then typing something else over it kept the
  earlier choice, so a plant could be saved with a strain other than the one
  shown. Typing an exact strain name without clicking it in the list now
  selects it.

### Security
- Updated libraries: security fixes in Go's crypto, image and text
  packages, a newer SQLite driver, and Go 1.27.1 for the Docker image.

## [1.0.0] - 2026-10-14

The first release under the name BudMinder.

### Added
- **Home Assistant sensors:** connect BudMinder to Home Assistant in
  Settings (address and a long-lived access token, with Test connection),
  then scan and add any of its numeric sensors from Manage sensors. Govee,
  SwitchBot, Inkbird, Zigbee, ESPHome and every other sensor Home Assistant
  supports can now sit in a tent next to AC Infinity and Ecowitt readings.
  Read-only: BudMinder never changes anything in Home Assistant.
- **Today page:** what needs attention, every tent's live readings, its camera
  and plant cards, with water and feed logging from each card.
- **Plant page with a daily notebook:** one entry per plant per day, with that
  day's activities, measurements (water amount, height) and photos side by
  side; a stage track from germination to harvest with estimated harvest
  dates; an "All plants" view; notebook export to CSV or Excel.
- **Seed Vault and Wanted list:** seed counts, age (with a warning past two
  years), seed type and storage location; − / + one seed, Restock, and start a
  grow from the list; sort by oldest seeds first.
- **Strain pages:** every grow of a strain with yields and flowering times,
  the strain's family, potency, effects, terpenes and photos from your grows.
- **StrainCompass lookup:** search and import strains with THC/CBD ranges,
  effects, flavors, terpenes, medical uses and parents, reviewed before saving.
  StrainCompass and CannaDB lookups are on by default.
- **Environment page:** every sensor in a tent on one timeline (1 hour to 7
  days or a custom range); click or drag a marker line to read all sensors at
  one moment. **Manage sensors** page to scan, add, name and place sensors.
- **Settings** rebuilt: grouped, searchable, saves as you go.
- Imperial or metric units for strain height and yield, and sensor temperatures.
- Breeder type-ahead seeded with about 1,200 breeder names.
- Docker images for amd64 and arm64 on GitHub Container Registry, and
  ready-to-run programs for Windows, macOS and Linux on each release.

### Changed
- New name, logo and icons. New installs log in with admin / budminder (you
  are asked to change it at first login).
- Every page redesigned, with a new top menu and dark mode throughout.
- Everything is served from your own server; pages no longer load fonts or
  scripts from other sites.
- Download names start with `budminder-` (backups, database, notebook export).
  Older `isley-backup-*.zip` files still restore.
- Startup settings are now named `BUDMINDER_…` (for example
  `BUDMINDER_DB_DRIVER`). The older `ISLEY_…` names still work, and the SQLite
  file stays `data/isley.db`, so existing setups keep working.

### Fixed (problems carried over from Isley)
- "Database is locked" errors when saving activities, caused by two slow
  background jobs holding the database.
- Saving sensor readings got slower and slower on SQLite as the history grew.
- Dates shown a day early for time zones west of UTC.
- Pages failing to load for plants or strains missing a strain, tent or
  breeder.
- The estimated harvest date could show "0000-12-31".
- Sensor readings of exactly 0 sent through the API were rejected; they are
  now stored.
- Strain names with an apostrophe showed stray backslashes.
- Importing the same strain from CannaDB for a second breeder overwrote the
  first one.
- Typing a breeder's name could create a duplicate breeder.
- New strains didn't appear on the Strains list until the page was reloaded.
- Adding a plant together with a brand-new strain could fail.
- Changing an activity's type (for example from Note to Water) wasn't saved.
- The Log activity window opened with the previous note already filled in.
- Errors that crashed a page weren't recorded in Settings → Logs.
- The Restore Backup card showed raw HTML code instead of formatted text.
- Backups now include strain effects, flavors, terpenes, medical uses and the
  daily notebook.

## [2.3.0] - 2026-06-23

### Added
- EcoWitt `ch_ec` support: WH52 soil sensor reporting soil moisture, soil
  temperature, and electrical conductivity (converted to mS/cm), registered
  per channel.

### Changed

### Deprecated

### Removed

### Fixed
- Deleting a sensor that had hourly-rollup data failed with "Failed to delete
  sensor". `DeleteSensorByID` now purges `sensor_data_hourly` and
  `rolling_averages` rows alongside `sensor_data` within a single transaction,
  so the foreign key on `sensor_data_hourly` no longer blocks the delete
  (#206).

### Security

## [2.2.0] - 2026-06-18

### Added
- CannaDB strain import. When enabled under Settings → "CannaDB Strain Import",
  the strain library gains an "Import from CannaDB" button that searches the
  public CannaDB database (cannadb.org) by name and one-click imports a chosen
  strain — name, breeder, indica/sativa lean, autoflower, descriptions, cycle
  time, source URL and parent lineage — into the local library. Records are
  keyed on the CannaDB AT-URI so re-importing updates in place instead of
  duplicating, and imported strains show a "View on CannaDB" link to the full
  record (THC/CBD, yield, terpenes, effects and other fields Isley doesn't
  store locally). The integration is read-only, unauthenticated, and honors
  CannaDB's rate limits with backoff. Disabled by default. An optional API-URL
  override is available for self-hosted CannaDB endpoints.
- Per-zone derived Vapor Pressure Deficit (VPD). When a zone is configured with
  a leaf-temp offset (°F) plus temperature and humidity source sensors, Isley
  computes canopy VPD each poll cycle (Tetens formula) and stores it as a
  regular `derived` sensor reading, so it both displays on the plant page and
  graphs over time. The plant-page VPD chip is colored by the plant's current
  growth stage's ideal range — green (in range), blue + up-arrow (too low),
  red + down-arrow (too high). New per-stage ideal-range editor under
  Settings > Customization (seeded Seedling 0.4–0.8, Veg 0.8–1.2,
  Flower 1.2–1.5 kPa) and new per-zone VPD inputs in the zone edit modal.
  Adds migration 019. (PR #187, contributed by @evelinwa)

### Changed
- CI/build dependency bumps:
  - `actions/checkout` 4 → 6
  - `actions/setup-go` 5 → 6
  - `actions/github-script` 7 → 9
  - `docker/setup-buildx-action` 3 → 4
  - `crazy-max/ghaction-import-gpg` 6 → 7
  - Docker runtime base `alpine` 3.23 → 3.24

### Deprecated

### Removed

### Fixed
- The activity log's empty-state message now centers correctly, matching the
  plants/strains/sensors empty states (the `.activities-empty` block was
  missing the flex centering rules). (PR #185, contributed by @ababoude)
- Completed the French (`fr`) translations for the activity log / notebook /
  export strings (issue #148), which were still placeholder `NEEDS_TRANSLATION`
  values. (PR #184, contributed by @ababoude)

### Security
- Bump golang.org/x/crypto to 0.53.0
- Bump golang.org/x/text to 0.38.0
- Bump golang.org/x/image to 0.42.0
- Bump modernc.org/sqlite to 1.52.0

## [2.1.0] - 2026-06-06

### Added
- EcoWitt sensor support now covers `ch_aisle` (WH31/WN31 multi-channel
  temperature & humidity) and `common_list` outdoor weather-station sensors
  (WH32/WN32, WS80, WH65, WS90 — outdoor T&H, wind, rain, UV, barometric
  pressure, light). These keys appeared in the gateway's `/get_livedata_info`
  response but were previously dropped on scan, so users running outdoor or
  greenhouse stations saw nothing register. Includes defensive handling for
  mixed hex/decimal sensor-ID formats across firmware versions and for
  embedded-unit / dash-placeholder values. (PR #176, contributed by
  @evelinwa)
- The Plants view auto-switches to the Harvested tab on initial load when the
  Living tab is empty — handy after wrapping up a run and inventorying
  harvested plants only. (PR #170, contributed by @anon11215)

### Changed
- The add/edit strain forms now surface the server's validation message in the
  failure toast instead of a generic "update failed" / "Failed to add strain",
  so the offending field is actionable.
- Removed an inconsistent `html.EscapeString` on the `description` field
  returned by `/strains/in-stock` and `/strains/out-of-stock`. The list pages
  don't render the description, but the pre-escape would have seeded a
  double-escape spiral for any consumer that round-tripped the value back
  through a save.
- GitHub Actions release pipeline bumps:
  - `actions/upload-artifact` 4 → 7
  - `sigstore/cosign-installer` 3.5.0 → 4.1.1
  - `softprops/action-gh-release` 2 → 3
  - `docker/setup-qemu-action` 3 → 4
  - `docker/build-push-action` 6 → 7

### Deprecated

### Removed

### Fixed
- #146 (strain regression): v0.2.0's new strain URL validation rejected
  pre-existing URLs stored without an `http(s)://` scheme (common before
  validation existed). Because the edit modal sends the saved URL back
  verbatim, editing **any** field of such a strain — and adding a strain with
  a schemeless URL — failed with a generic `update_error` /
  `Failed to add strain` toast. Schemeless URLs are now normalized
  (`https://` prepended) on add/update and persisted clean; dangerous schemes
  (`javascript:`, `ftp://`, …) are still rejected. The `description` /
  `short_desc` length caps were also relaxed so legacy long free text no
  longer blocks updates.
- `UpdateStrainHandler` now refreshes the in-memory strain cache after a
  successful update — it regressed in the v0.2.0 ConfigStore refactor and the
  UI showed stale strain data until the next restart.
- Follow-up to #146 (strain debugging): the dedicated edit page at
  `/strain/:id/edit` was still showing a generic "Update failed" toast even
  after the previous round of validation work, because `strain-edit.js` was
  missed when `strain-add.js` and the (unused) edit modal were updated to
  parse the server's JSON `error` body. The live editor now surfaces the
  actual validation message the same way.

### Security
- Bump golang Docker base to 1.26.4-alpine3.23
- Bump golang.org/x/crypto to 0.52.0
- Bump golang.org/x/text to 0.37.0
- Bump golang.org/x/image to 0.41.0
- Bump github.com/quic-go/quic-go to 0.59.1
- Bump modernc.org/sqlite to 1.50.1

## [0.2.0] - 2026-04-29

### Added
- Fixed an ordering bug when uploading multiple plant images at once
  where descriptions and dates could be paired with the wrong image. (PR #157)
- The plant detail page now has prev/next arrows in the hero and responds to ArrowLeft / ArrowRight keyboard navigation, cycling within the plant's current top-level state (Living / Harvested / Dead). (PR #158)
- Activities can now be flagged as "watering" and/or "feeding". The built-in "Water" and "Feed" activities are migrated to set the matching flag, and the dashboard "days since last watering / feeding" calculations now use the flags rather than hardcoded names — so renaming or translating the built-in activities no longer breaks tracking. (PR #160)
- Activities can now be linked to metrics. When an activity type has linked metrics, the relevant measurement fields appear on the activity-entry form (single-plant, multi-plant, and edit modals), so values like fertilizer amount or pH can be captured alongside the activity rather than buried in the notes. Required vs. optional metrics are configurable per activity in Settings, and recorded measurements stay linked to the activity that produced them. (PR #161)
- Extensive Testing overhaul, dramatically improved test coverage
- New `ISLEY_SECURE_COOKIES` documented in the README env-var table — set to `true` when fronting Isley with a TLS reverse proxy.
- `dependabot.yml` now also tracks `docker` and `github-actions` ecosystems so base-image and action bumps surface as PRs instead of stale pins.
- New `ISLEY_HSTS_MAX_AGE`, `ISLEY_HSTS_INCLUDE_SUBDOMAINS`, and `ISLEY_HSTS_PRELOAD` environment variables documented in the README — opt-in `Strict-Transport-Security` for HTTPS-only deployments.
- `strain_lineage` now travels through the SQLite→PostgreSQL bootstrap migration tool (`model/sqlite_to_postgres.go`), so users migrating an existing SQLite install with lineage data no longer silently lose it on the Postgres side.

### Changed
- The activities page now matches the look and feel of the plants, strains, and sensors pages: in-page search, filter dropdowns, sortable column headers, and a result count, with no full-page reload between filter changes. CSV and XLSX export honor the active filters. Behind the scenes, the `/activities/list` JSON endpoint now accepts a larger `page_size` so the page can render the full activity log client-side. Shared CSS for the controls bar and table styling across the four list views was deduplicated. (PR #159)
- `/health` now pings the database with a 2-second timeout and returns 503 when the DB is unreachable, so the Dockerfile HEALTHCHECK no longer reports a container with an offline backend as healthy.
- The shipped `docker-compose.{sqlite,postgres,migration}.yml` files now resolve the Isley image as `dwot/isley:${ISLEY_VERSION:-latest}` so deployments can pin a specific release without editing the compose file.
- `ISLEY_DB_SSLMODE` README description corrected to show the actual `disable` default and the recommended values for TLS-enforcing Postgres hosts.
- AC Infinity / EcoWitt scan handlers now surface upstream network and parsing failures as `502 Bad Gateway` (with localized error keys) instead of silently returning `200 OK`.
- The `/api/overlay` endpoint now shares the ingest rate limiter (60 req/min/key) so an unauthenticated misconfiguration can no longer hammer it unbounded.
- Bumped Linux release-binary Go toolchain in `.github/workflows/release.yml` from `1.25.0` to `1.25.8`, matching the test jobs.
- GitLab CI `sign-dev` and `publish_dev_to_github` jobs upgraded from `alpine:3.20` to `alpine:3.23` to match the Dockerfile runtime base.
- All activity write paths (create, edit, delete, multi-plant create) now run inside database transactions. Partial failures no longer leave the activity log in a half-written state, and multi-plant creates pay one WAL fsync instead of N on SQLite.
- AC Infinity / EcoWitt scan handlers now route their sensor registration through the locked `findOrCreateSensor` helper, eliminating an unprotected SELECT-then-INSERT path that could create duplicate rows under concurrent scans.

### Deprecated

### Removed
- Removed the per-service `healthcheck:` blocks from the shipped
  `docker-compose.*.yml` files for the `isley` service. Compose-level
  healthchecks fully override the Dockerfile `HEALTHCHECK`, so the
  hardcoded `localhost:8080` probe ignored `ISLEY_PORT` even after the
  v0.1.42 Dockerfile fix. The Dockerfile healthcheck (which honors
  `${ISLEY_PORT:-8080}`) is now the single source of truth.
- Deleted the unused `jsonify` template helper (returned unescaped JSON; previous audits flagged it as a footgun) and the duplicate `formatDateISO` template func — `formatDate` already produced an identical ISO date.
- Removed two redundant placeholder/args slice loops in `getPlantsByStatus` whose results were immediately discarded by a re-declaration on the next line.
- Dropped the unused `ISLEY_MIGRATE_SQLITE` line from `docker-compose.migration.yml` — the variable was never read by Go code (the migration scan uses `ISLEY_DB_FILE`).

### Fixed
- Reopened #146: shipped Compose files were overriding the Dockerfile
  healthcheck and pinning the probe to port 8080. Users who changed
  `ISLEY_PORT` saw the container marked unhealthy. Resolved by removing
  the redundant Compose healthcheck blocks; existing deployments may
  need to `docker compose up -d --force-recreate` (or edit their local
  compose file) to pick up the new behavior.
- Sensor ingest endpoint no longer creates duplicate sensor rows under concurrent ingest of the same (source, device, type). Existing duplicates are merged on upgrade.

### Security
- Plant image uploads are now bounded with `http.MaxBytesReader` (250 MB per request, 50 MB per file) and rejected with `413 Request Entity Too Large` when exceeded — previously, files above the in-memory threshold spilled to disk unbounded.
- `LinkSensorsToPlant` now verifies every supplied sensor ID exists before persisting the JSON column, rejecting dangling references with `400` instead of silently storing them.
- Strain create/update endpoints now length-validate `name`, `description`, `short_desc`, and `new_breeder`, and reject `url` values that are not http/https — closes a long-standing input-validation gap on the strain form.
- Plant activity, measurement, and status edit endpoints now cap `note` at `MaxNotesLength` (5000) and reject malformed `date` values via the new `utils.ValidateDate` helper.
- Rate-limit logs no longer record raw `X-API-KEY` values; offending callers are now identified by a non-reversible 12-char SHA-256 prefix, preserving correlation while removing the credential from logs.
- `app.NewEngine` now requires `SessionSecret` to be at least 32 bytes (was: any non-empty length), preventing weak session keys.
- Trusted-proxy list now includes the IPv6 unique-local block (`fc00::/7`), so deployments that front Isley with an IPv6 reverse proxy see accurate `c.ClientIP()` values for rate limiting and audit logs.
- CSP-nonce generation now aborts the request with `500 Internal Server Error` on `crypto/rand.Read` failure instead of serving a page with a predictable empty nonce.
- Bumped bcrypt cost from 10 to 12 for password and API-key hashing. New env var `ISLEY_BCRYPT_COST` lets test suites lower the cost without weakening production defaults.
- Bounded watcher and scan response bodies with `io.LimitReader` (4 MiB cap) so a slow-drip server (notably user-supplied EcoWitt LAN addresses) cannot stream unbounded payloads inside the request timeout.
- Capped the `sensor_data_hourly` rollup queries with the same `MaxRawDataRows` limit the raw-data branches already used (defensive only).

## [0.1.42] - 2026-04-25

### Added
- Added #148 Activities list full view and export.  Activity log is now a top level item with searching / filtering /
export.  Additionally the plant details page includes an expandable "Notebook" view with activity details displayed.

### Changed
- Rebuilt the CI/CD pipeline around a CHANGELOG-driven release ceremony.
  Release notes now come from the curated `CHANGELOG.md` section matching
  `VERSION` rather than from parsed commit messages, which were structurally
  lossy after the GitLab → GitHub squash sync.
- GitHub workflow adds OCI image labels (revision, source, version, created)
  so published Docker Hub images are traceable back to the commit that built
  them.
- GitLab → GitHub squash-sync commit message now embeds the originating
  GitLab short SHA for cross-registry traceability.
- Tightened `VERSION` discipline: release workflow rejects a push to `main`
  if the tag already exists or the version string isn't strict SemVer.

### Deprecated

### Removed

### Fixed
- Fixed #146 Healthcheck didn't respect ISLEY_PORT

### Security
Bump golang to 1.25.9 for security updates
Bump modernc.org/sqlite to 1.49.1
Bump golang.org/x/text to 0.36.0
Bump golang.org/x/image to 0.39.0
Bump golang.org/x/crypto to 0.50.0

## 0.1.41b and earlier

Prior releases are recorded on
[GitHub Releases](https://github.com/dwot/isley/releases). Beginning with
`0.1.42` all user-visible changes are tracked here.
