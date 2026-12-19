# Manage transfers

## Find a task

Use the sidebar to filter downloading, seeding, completed, paused, or attention-needed tasks. Search and sort the queue, or use the tag filter to narrow it further.

Task and file searches highlight matches. Press Escape in the search field or click its clear button to restore the list. In a wide window, drag the divider to resize the inspector. Double-click it to reset the width. Hiding and reopening the inspector keeps its scroll position for the same task.

Select a task to inspect its progress, file tree, and connections. The Connections tab shows peer count, Tracker announce results, and failures. After a successful announce, it estimates the next announce time from the interval returned by the Tracker.

For an active task, choose **Connections → Reannounce to trackers** to request peers from HTTP, HTTPS and UDP trackers. Trackers that failed keep their retry delay. WebSocket trackers are unaffected.

Right-click a task to show its download location in Finder on macOS, File Explorer on Windows, or the default file manager on Linux.

## Pause and resume

Pause or resume one task from its controls. To stop a group temporarily, choose **Pause All**, then **Resume Paused Batch** when you are ready.

Resuming a batch preserves tasks you had already paused individually. Manual pauses and the most recent paused batch survive app restarts.

## Set bandwidth and concurrency

Open **Settings → Downloads & Seeding** to set upload and download limits and the maximum number of concurrent downloads. Normal bandwidth limits accept KB/s or MB/s; **0 means unlimited**.

Use the speed-limit toggle to apply temporary limits. For limits that follow your daily routine, see [scheduled limits](automation.md#schedule-speed-limits).

## Choose a seeding policy

Seeding shares downloaded pieces with other peers. Choose a default policy in **Settings → Downloads & Seeding**, or override it for a task in the inspector.

| Policy              | Behavior                                                       |
| ------------------- | -------------------------------------------------------------- |
| Stop on completion  | Stop when the selected download completes.                     |
| Target share ratio  | Seed until the configured upload-to-download ratio is reached. |
| Unlimited ratio     | Continue seeding without a share-ratio limit.                  |
| Optional time limit | Stop after a cumulative amount of active seeding time.         |

The time limit can be used alongside a ratio policy. It counts active seeding time rather than elapsed time since import.

For initial distribution, choose **Seeding Policy → Super-seeding** in the task overview. This option is off by default and saved per task. Once all pieces are present, Rivu offers each new peer one piece at a time and waits for another peer to report that piece before offering the next. Existing connections and seeding limits stay unchanged.

## Keep downloading in the background

On macOS, close the main window and reopen it from the Dock or menu bar. On Windows and Linux, transfers continue after the last window closes when Rivu has created a system tray icon. Without a tray, closing the last window starts the quit process.

The macOS menu bar and Windows tray panels show speeds and active transfers. On Linux, use the tray menu to pause transfers, toggle limits, add a download, or reopen the window.

Quitting Rivu saves the session and stops transfers. On restoration, downloaded data is verified instead of trusting a saved percentage.

## Remove a task

Removing a task **keeps downloaded files by default**. Moving files to Trash or the Recycle Bin is a separate option, available only for files recorded as owned by that transfer. Adopted files remain on disk.

If moving files to Trash partly fails, Rivu records the completed steps and reports the problem. It does not fall back to permanent deletion. See [troubleshooting](troubleshooting.md) before retrying a failed removal.
