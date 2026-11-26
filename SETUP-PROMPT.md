# Setup prompt for an agent

Copy the block below into a coding agent on the machine where Otty should show the panel.

```text
Set up the Snippets details-panel view (snippets-view) on this machine. Do this
inside an Otty pane, with OTTY_PANE_ID set; if it is empty, stop and say so.

Run the installer from the project's default branch, then check what it did:

1. Install
   curl -fsSL https://raw.githubusercontent.com/elonnzhang/snippets-view/main/install.sh | sh

   It downloads the latest release, places the binary at ~/.local/bin/snippets-view,
   adds or updates its entry in the `details-view` list with `otty config set` (the other details
   views stay as they are), reloads the config and stops any old view. Data from an older
   otty-snippets-view install moves to ~/.config/snippets-view.

2. Verify
   - otty config validate   (must pass)
   - otty config get details-view   (one line must contain command="/…/.local/bin/snippets-view", and
     the views that were there before must still be listed)
   - Tell me that Otty does not restart a running view, so I have to press ⌘⇧R twice
     (close and reopen the details panel).

3. Leave alone
   - Do not enable or change `ipc-allow-send-keys`. It is Otty's global security switch for
     letting a view send text to a terminal pane, and I decide whether it is on. Just mention in
     your report that run/fill will report "rejected (check ipc-allow-send-keys)" while it is off.

4. Report back
   - The exact config line and the installed version (cat ~/.config/snippets-view/.version)
   - The results of validate and the config read
   - What I need to do next (⌘⇧R twice)
   - Where the data lives: snippets in ~/.config/snippets-view/recipes/*.ottyrecipe (Otty's text
     snippets are copied there once on first run); groups and UI state in
     ~/.config/snippets-view/groups.json
   - If the panel comes up blank, ask me what it shows instead of restarting Otty repeatedly
```
