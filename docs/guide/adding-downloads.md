# Add downloads

Rivu accepts `.torrent` files and magnet links, including v1, v2-only, and hybrid torrents.

## Open a torrent

Choose **Add Download** (**⌘N** on macOS or **Ctrl+N** on Windows and Linux), use **Open Torrent** (**⌘O** on macOS or **Ctrl+O** on Windows and Linux), or drag a torrent file into the main window. Rivu can also handle torrent files and magnet links opened with the app.

Choose a destination, select **Read and Review**, and check the contents before adding the task. Add tags in the review sheet if you want to organize the transfer immediately.

For a trusted torrent that includes Web Seeds, select **Allow HTTP downloads from Web Seeds** in its review. The option applies to that task and lets Rivu download and verify pieces even when no BitTorrent peers are reachable. Web Seed servers receive your HTTP requests.

## Preview a magnet link

Paste the magnet link into **Add Download** and select **Read and Review**. Rivu retrieves metadata so you can inspect the torrent name, size, and file tree before starting.

- The preview does not write download payload to your destination.
- You can cancel or retry it; closing the sheet cancels it too.
- A preview times out after 45 seconds if metadata cannot be resolved.

Until metadata establishes whether a torrent is private, Rivu uses only the trackers or peers explicitly included in the magnet. A link without either is rejected. Rivu does not fetch arbitrary metadata-source URLs or use Web Seeds from magnet links.

If resolution fails, check the source link and your connection, then [review the troubleshooting steps](troubleshooting.md).

## Choose files and priorities

Expand folders in the file tree, search for a name, and choose **High**, **Normal**, or **Skip** for files or whole directories. Scroll through large file lists, and use the left and right arrow keys to collapse or expand the selected folder. While searching, a folder priority applies to matching files only. At least one file must remain selected.

Skipping a file does not always mean zero bytes on disk: adjacent files can share a torrent piece, and some bytes may be needed to finish a selected file.

You can adjust file priorities later in the task inspector.

## Reuse existing files

For a new download, use a destination without conflicting payload files. To continue from data you already have:

1. Select the directory that contains the torrent's top-level name.
2. Enable **Adopt and verify existing files**.
3. Review and add the task.

When the task runs, Rivu checks the data and downloads missing or damaged pieces. Adopted files are retained when you remove the task and cannot be moved to Trash or the Recycle Bin through Rivu.

To point an existing task to another directory, use [Change Location](troubleshooting.md#the-download-directory-has-changed). That command updates the task's location; it does not move files for you.
