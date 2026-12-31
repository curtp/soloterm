# Terminal App for Tracking Solo TTRPG Sessions

![Screenshot](docs/main_screen.png)

This started out as a project to learn the Go programming language and turned into something I've been using to track my solo TTRPG sessions.

People expressed interest in it, so I thought I'd put it up here on Github.

To install, see the [Installing](#installing) section below.

## Features
* Create multiple games and track multiple sessions per game
* Create simple characters for quick reference in the app, with a link to the full character sheet
* Support for tags and quick notations based on [Lonelog](https://zeruhur.itch.io/lonelog)
* Dice Rolling
* Searching game sessions
* Random Tables
* Rolling on lists and random tables
* Snippets for saving frequently used dice rolls and expressions for quick reuse
* Mouse free navigation
* Import/Export session logs
* Preview session logs and notes as formatted Markdown

## Games
Games are just a name for adding session logs to. You'll need to add a game before adding logs.

## Sessions
Sessions is just a text area where you can type out your log. It's a simple text editor, but you can write in Markdown and press F6 to preview it formatted. Press F6 or Esc to go back to editing. This works for the game's Notes too.

You can also import/export session logs.

### Lonelog Tags
![Screenshot](docs/using_tags.png?v=1)

Check out [Lonelog](https://zeruhur.itch.io/lonelog) for using tags in your TTRPG session logs.

When logging your session, you can press keys (F2 = Character Action, F3 = Oracle Question, F4 = Dice) to quickly insert a template. Press Ctrl+T to open up the tag modal to select a template to insert.

The Active Tags section displays the list of "open" tags from all of the logs in the game.

The Notes Tags section includes tags that are in the Notes section of the game.

Picking one of those tags will insert it into the log where you can fill out the details.

### Configuring Tags
When the application starts for the first time it creates a `config.yaml` file with sensible defaults. You can edit this file to change the available tags. Press **F1** in the app to see the exact path to your config file.

See the [Configuration](#configuration) section for full details.

## Notes
![Screenshot](docs/notes_screen.png)

Separate from sessions is a notes section. Notes are for tracking things that live on beyond sessions, like key NPCs, adventure hooks, locations.

As with logs, you can use Markdown in the notes. Pressing F6 will enter preview mode.
![Screenshot](docs/notes_screen_preview.png)

## Searching
![Screenshot](docs/search.png)

You can search notes and sessions, then quickly jump to the entry by selecting it from the list of results.

## Characters
![Screenshot](docs/characters.png?v=1)

There are 2 sections for managing characters in the app. The top section is where you add a character's information (name, system, role, species). The bottom section is the sheet where you track attributes.

The sheet is a list of name/value entries. Entries can be standalone or grouped under a section header. Sections keep related entries together and move as a group.

To create a section, like "Skills" with "Swordmaster" in it:

1. Press **n** in the character sheet to add an entry. Enter `Skills` for the name, leave the value blank, pick `- New -` for the section, and save.
2. Press **n** again. Enter `Swordmaster` for the name and leave the value blank, make sure `Skills` is picked for the section, and save.

Skills is underlined as a section header once it has an entry in it. Values are optional, and a section can have one too, like `Strength` with a value of `d6`.

It's recommended to track only simple things here. It's not a rich character sheet by any means.

Depending on the game you're playing, the entire character sheet may fit in this area. If it doesn't, add a link to the full one.

### Linking to a Full Character Sheet
Use the sheet in the app for the things that change as you play, and keep the rest online. Edit the character and add the address to the "Full Sheet" field. Then press **o** in the character list or the sheet to open it in your browser. If there's no browser to open, like when running over SSH, the app shows the address instead.

It works with any web page. If you need somewhere to keep your sheets, I also make the [Squidhead Games Companion](https://play.squidhead.games). You can build character sheets to fit the system you're playing. It's free to use, with no ads.

## Random Tables
![Screenshot](docs/tables.png)

You can manage random tables right within the application. Once you have tables, you can roll on them in the dice roller. You can also import and export tables for easy management.

## Rolling Dice
![Screenshot](docs/rolling_dice.png?v=2)

You can roll dice from anywhere in the app. It follows the typical dice notation and allows tagging rolls with a label.

When launching the roller from within the session log, you can insert the roll result where the cursor is in the text area.

### Rolling On Lists
![Screenshot](docs/roll_lists.png?v=1)

Sometimes you want to select from a random list of things. The dice roller allows you to define a list and pick a random entry. You can also adjust the number of entries by adding a number for it. The dice roller will include the entry the number of times provided, increasing the likelihood of it being selected.

### Rolling On Tables
![Screenshot](docs/roll_tables_display.png?v=1)

When you've added random tables to the application, you can easily roll on them by typing `@` in the roller. The list of tables will appear. As you start typing, the list will filter to matching results. If the top entry in the list matches, hit the tab key to select it.

![Screenshot](docs/roll_tables.png?v=1)

The roller will then pick an entry from the table.

You can include a table with other dice or lists and the roller will select an entry from it.

#### Sub-Tables
A table entry can include other tables. Put the name of the table in brackets and the roller will pick an entry from it. For example, say you have these three tables:

| Encounter | NPC | Mood |
|-----------|-----|------|
| A [Mood] [NPC] blocks the road | Guard | Nervous |
| You hear a [NPC] nearby | Merchant | Angry |

Rolling on `@Encounter` could give you:

```
A [Nervous] [Merchant] blocks the road
```

The brackets stay in the result so you can see which parts were rolled.

* Upper and lower case don't matter, so `[npc]` works too.
* If tables in different categories share a name, include the category, like `[People/NPC]`. Otherwise the roller picks from all of them.
* The entries in a sub-table can include other tables as well, up to five levels deep.
* If there's no table with that name, the text is left as you typed it. This means you can still use Lonelog tags in your tables.

### Roll Snippets
![Screenshot](docs/snippets.png)

You can save frequently used rolls as a snippet, then easily select and use it in the roller. It speeds up rolling, especially on multiple tables. You can get to the Snippets from the Roll modal.

You can have game specific snippets and global snippets which are available to all games.

# Installing

SoloTerm is a single binary with no dependencies. Download it, make it executable, and run it.

## 1. Download the binary

Go to the [Releases](https://github.com/curtp/soloterm/releases) page and download the file that matches your system:

| OS      | Architecture              | File to download              |
|---------|---------------------------|-------------------------------|
| macOS   | Apple Silicon (M1/M2/M3)  | `soloterm_Darwin_arm64`       |
| macOS   | Intel                     | `soloterm_Darwin_x86_64`      |
| Linux   | ARM (Raspberry Pi, etc.)  | `soloterm_Linux_arm64`        |
| Linux   | 64-bit (most desktops)    | `soloterm_Linux_x86_64`       |
| Windows | ARM                       | `soloterm_Windows_arm64.exe`  |
| Windows | 64-bit (most desktops)    | `soloterm_Windows_x86_64.exe` |

Not sure which Mac you have? Apple menu → About This Mac. If it says Apple M1/M2/M3, download the ARM build. If it says Intel Core, download the x86_64 build.

### Check the download (optional)

To make sure the file wasn't damaged or changed on the way, compare its checksum with the `sha256` value GitHub shows next to it on the Releases page:

```bash
shasum -a 256 soloterm_Darwin_arm64   # replace with your downloaded filename
```

On Windows, run `Get-FileHash <file>` in PowerShell.

## 2. Make it executable (macOS / Linux only)

Open a terminal in the folder where you downloaded the file and run:

```bash
chmod +x soloterm_*
```

If macOS blocks the app, go to **System Settings → Privacy & Security** and click **Open Anyway**.

## 3. Run it

```bash
./soloterm_Darwin_arm64   # replace with your downloaded filename
```

**Optional:** move the binary somewhere on your PATH so you can launch it from anywhere:

```bash
mv soloterm_Darwin_arm64 /usr/local/bin/soloterm
soloterm
```

On Windows, run the `.exe` from PowerShell, Command Prompt, or Windows Terminal. Double-clicking it may cause the window to close immediately when the app exits, so running it from a terminal is recommended.

# Configuration

When the app starts for the first time it creates a `config.yaml` file with sensible defaults. You can edit this file to change how the app behaves. Press **F1** to see where the file is on your machine. The default locations are:

| Platform | Path |
|----------|------|
| macOS    | `~/Library/Application Support/soloterm/config.yaml` |
| Linux    | `~/.config/soloterm/config.yaml` |
| Windows  | `%AppData%\soloterm\config.yaml` |

## Core Tag Templates (`core_tags`)

These are the templates inserted when you press **F2** (Character Action), **F3** (Oracle), and **F4** (Dice). You can change the `template` value under each entry to whatever works for your game system.

```yaml
core_tags:
  action:
    template: "@ \nd: ->\n=> "
  oracle:
    template: "? \nd: ->\n=> "
  dice:
    template: "d: ->\n=> "
```

If you leave a template blank or remove the entry entirely, the app will put the default back on the next startup.

## Tag Types (`tag_types`)

This is the list of tags shown in the tag selector (**Ctrl+T**). Each one has a `label` shown in the UI and a `template` that gets inserted when you pick it.

```yaml
tag_types:
  - label: Location
    template: "[L: | ]"
  - label: NPC
    template: "[N: | ]"
```

Add, remove, or change these to suit your game.

## Tag Exclude Words (`tag_exclude_words`)

Any tag whose data section contains one of these words won't show up in the Active Tags list. The matching is case-insensitive. It's handy for hiding tags you've already resolved or closed out.

```yaml
tag_exclude_words:
  - closed
  - abandoned
```

## Start in Preview (`start_in_preview`)

By default, sessions and notes open in the editor. If you'd rather start by reading them as formatted Markdown, set this to `true`.

```yaml
start_in_preview: true
```

The first session or notes you open will be shown in the preview. Press **F6** to switch to the editor, and it will stay there as you move between sessions. New sessions always open in the editor.

If your `config.yaml` was created by an older version of the app, this setting won't be in it. Just add the line.

## Preview Shading (`preview_shading`)

The app uses your terminal's colors, so if you've changed them, the text in the app changes too. The one exception is the gray background behind inline code and every other table row in the preview. If it makes the text hard to read with your colors, set this to `false` to turn it off.

```yaml
preview_shading: false
```

## Database Location (`database_dir`)

By default the database is stored alongside the log file in the platform data directory. If you want to keep it somewhere else, like a Dropbox folder so your sessions sync across machines, just set this to the directory you want.

```yaml
database_dir: /home/user/Dropbox/soloterm
```

The database file is always named `soloterm.db`, so just point this at the folder.

If you set the `DB_PATH` environment variable to a full file path, that takes priority over this setting.

# Running From Source

You can use Docker, or install [Go](https://go.dev/dl/) 1.26.12 or newer.

## With Docker

Everything you need is in the container. From the project folder, start it and run the app:

```bash
docker compose up -d
docker compose exec soloterm go run .
```

The first run takes a little longer while it downloads and builds everything. Your games are saved in the project's `data` folder, along with `config.yaml` and the log.

The container can't open a browser on your computer, so opening a full character sheet shows its address instead.

To run the tests:

```bash
docker compose exec soloterm go test ./...
```

If you use an editor that supports dev containers, like VS Code, you can open the project in the container instead.

## With Go

```bash
go run .
```

This uses the same games and settings as the downloaded app. To keep them separate while you're trying things out, set `SOLOTERM_WORK_DIR` to another folder:

```bash
SOLOTERM_WORK_DIR=./data go run .
```

## Building

`build.sh` builds the app for every platform and puts the files in the `bin` folder.

# Contributing/Reporting Issues
This is a little side project that I used to learn Go which expanded into what it is today. While I
didn't intend for this to turn into full on open source project, I'm happy to provide the source here.

* If you want to fork the code and alter it, go for it. The license is MIT, so do what you want.
* PRs welcome! But please file bugs and or enhancements and refer to them.
* If you find a problem with the app, feel free to open an issue here and if I get time I'll check it out. Or, if you like, fix it and submit a PR.
