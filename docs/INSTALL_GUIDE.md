# How to install Game Room and add your own games

Do one step at a time, from top to bottom. Almost every step has a picture. The **red box** shows what to press.

- [Part 1: At home](#part-1-at-home)
- [Part 2: Install it in the car](#part-2-install-it-in-the-car)
- [Part 3: Play](#part-3-play)
- [Part 4: Add your own games](#part-4-add-your-own-games)
- [Something went wrong?](#something-went-wrong)
- [Later: update or remove Game Room](#later-update-or-remove-game-room)

> **Use it only while parked.** Game Room is unofficial software and has been tested on one car. It changes files on your head unit, and you install it at your own risk.

## What you need

| | |
| --- | --- |
| <img src="../games_installer/web/looks/how-plug-1.jpg" alt="An ENET cable" width="260"> | **A BMW ENET cable.** One end fits the car. The other end looks like a home internet plug. Bluetooth plugs and USB (K+DCAN) cables **don't work**. |

- **A BMW with iDrive ID6 (NBT Evo).** Not sure? The installer checks your car before it changes anything.
- **A laptop** with Windows 10 or 11 (64-bit).
- **A USB Ethernet adapter**, but only if your laptop has no internet socket for the cable.
- **Internet on the laptop** while you sit in the car, for the Bavarian app. Wi-Fi from your phone is fine.
- **A wired Xbox One or Xbox Series controller** and its USB cable. It plugs into the car's USB port.
- **A car battery charger** is a good idea, because the car stays switched on.

Ten free games are included, so you can play straight away. PlayStation and PSP games are not included: you add your own in [part 4](#part-4-add-your-own-games).

# Part 1: At home

## Step 1. Download the Game Room installer

Open the [Releases page](../../../releases/latest). Scroll down to **Assets**. Click **ID6-Game-Room-Installer-v1.0.1-Windows-x64.exe**. A newer version has a higher number in its name.

<img src="guide/download.png" alt="Click the installer under Assets" width="700">

Want to check that the file is the real one? See [Download and check it](../README.md#download-and-check-it).

## Step 2. Download the Bavarian app

This free app unlocks the car so the installer can get in. It isn't made by us. Never pay for it.

Open **[ssh.bavarian-aa.uk](https://ssh.bavarian-aa.uk/)**. Scroll down to **Windows** and click **Download**.

<img src="guide/bavarian-download.png" alt="Click Download next to Windows" width="600">

If you get a zip file, right-click it, click **Extract All...**, then click **Extract**.

## Step 3. Check that both apps open

Double-click the Bavarian app, then the Game Room installer in your **Downloads** folder.

<img src="guide/open.png" alt="Double-click the Game Room installer" width="700">

Does a blue box say **Windows protected your PC**? Click **More info**, then **Run anyway**.

<img src="guide/smartscreen.png" alt="Click More info, then Run anyway" width="760">

The installer shows its **Terms of Use** the first time you open each new version. Read them, then click **I agree**.

<img src="guide/terms.png" alt="Click I agree under the Terms of Use" width="760">

You can change the language at the top right.

Both open? You're ready to go to the car.

# Part 2: Install it in the car

## Step 4. Switch the car on

Park somewhere safe and put the handbrake on. Press the **Start** button **without touching the brake**. Wait until the iDrive screen is fully on.

<img src="../games_installer/web/looks/how-plug-3.jpg" alt="Press Start without touching the brake" width="420">

## Step 5. Plug the cable in

The socket is under the dashboard on the driver's side, near your knees. Plug the cable in there. Plug the other end into your laptop.

<img src="../games_installer/web/looks/how-plug-2.jpg" alt="The socket is under the dashboard on the driver's side" width="420">

Now wait **one minute**. Leave Wi-Fi on. Windows may say "Unidentified network" or "No internet" for the cable. That's normal.

## Step 6. Unlock the car

Open the **Bavarian app**. Don't type anything. Click **Enable SSH**.

<img src="guide/bavarian-start.png" alt="Click Enable SSH" width="600">

Wait until the last line says **SSH: enabled**.

<img src="guide/bavarian-enabled.png" alt="The last line says SSH: enabled" width="600">

**Don't switch the car off now.** That locks it again, and you'd have to repeat this step.

If you see **Install** or **Pair** in the Bavarian app, leave them alone.

## Step 7. Find the car

Open the Game Room installer and click **Find car**.

<img src="guide/find-car.png" alt="Click Find car" width="760">

Does Windows ask about your **networks**? Click **Allow**.

<img src="guide/firewall.png" alt="Click Allow" width="560">

The installer finds your car and checks it by itself.

<img src="guide/finding.png" alt="Looking for your car" width="760">

## Step 8. Install

When the left side says **Connected**, it worked. Nothing has been changed on your car yet. Click **Install**.

<img src="guide/found.png" alt="Connected on the left, and the Install button" width="760">

Now wait. **Don't unplug the cable and don't switch the car off.**

<img src="guide/installing.png" alt="Installing" width="760">

It's finished when it says **Installed and verified Game Room**.

<img src="guide/installed.png" alt="Installed and verified Game Room" width="760">

## Step 9. Restart iDrive

Stay parked. Press and **hold the volume knob** until the iDrive screen goes dark. This takes about 30 seconds. Then let go.

The screen comes back by itself. Music, phone and navigation stop until then. **That's normal.**

You can unplug the cable now. **Game Room is installed.**

# Part 3: Play

## Step 10. Open Game Room

Plug the Xbox controller into the car's USB port.

On the car's screen, open **My Vehicle**, then **Game Room**. Choose **Play**.

<img src="guide/idrive-page.png" alt="The Game Room page on the iDrive screen, with Play at the top" width="700">

**Continue last save** goes straight to your newest saved game in Freedoom or Quake.

## Step 11. Choose a game

Move up and down with the **d-pad**. Press **A** to play. **B** leaves the list.

<img src="guide/car-list.png" alt="The list of games on the car's screen" width="560">

**To stop playing at any time**, press **BACK** on the iDrive controller, the one next to the gear lever. Save first: see below.

## The buttons

| Game | Buttons |
| --- | --- |
| **Freedoom, Tyrian, Quake** | Left stick moves. **RT** fires. **Menu** opens the game's own menu, where you save, load and quit. If it asks a question, **A** is yes and **B** is no. |
| **NES, Game Boy** | **A** (or **B**) is the A button. **X** (or **Y**) is the B button. **Menu** is Start and **View** is Select. |
| **PlayStation** | Starts with buttons laid out like a modern shooter. [Change this](#playstation-buttons) if a game feels wrong. |
| **PSP** | **A / B / X / Y** are Cross, Circle, Square and Triangle. The left stick is the PSP's stick. **LB** (or **LT**) is L, **RB** (or **RT**) is R. **Menu** is Start and **View** is Select. |

## Save, load and change game

**NES, Game Boy and PlayStation:** press the **Xbox** button in the middle of the controller. This menu opens:

<img src="guide/car-pause.png" alt="The menu with Resume, Save state, Load state, Reset game, Choose another game and Change buttons" width="460">

- **Save state** saves exactly where you are. **Load state** goes back there. There is one save state for each game.
- **Choose another game** goes back to the list. Save first.

**PSP:** the **Xbox** button closes the game and goes back to the list straight away. It doesn't save. **Save inside the game first**, the way you would on a real PSP.

**Freedoom, Tyrian and Quake:** press **Menu** and save in the game's own menu.

## Choose your own buttons

Every NES, Game Boy, PlayStation and PSP game can have its own buttons.

- **NES, Game Boy, PlayStation:** press the **Xbox** button in the game, then choose **Change buttons**.
- **PSP:** in the list of games, go to the PSP game and press **Y**.

Go to the button you want to change and press **A**. Then press the Xbox button you want to use for it.

<img src="guide/car-buttons.png" alt="Waiting for the new button" width="460">

If that Xbox button was already used, the two swap. **B** saves and goes back. **Reset to default** brings the normal buttons back.

This is the same screen for a PSP game:

<img src="guide/car-psp-buttons.png" alt="The buttons of a PSP game" width="560">

### PlayStation buttons

The PlayStation menu also has a line with the name of the button layout. It says **Modern shooter** for most games. Go to that line and press **A** to switch between:

- **Modern shooter**
- **Modern adventure**
- **Original PS1**, the same places as on a real PlayStation controller

The game remembers your choice.

# Part 4: Add your own games

You can do this as often as you like. You don't have to install Game Room again.

## Step 12. Get your files ready at home

Only use games and BIOS files that you made from your own discs, cartridges and console. We don't supply them and can't tell you where to download them.

| Console | Files that work |
| --- | --- |
| **PlayStation** | `.chd`, one file for each disc. Also add your [PlayStation BIOS](#the-playstation-bios). |
| **PSP** | `.iso`, `.cso`, `.pbp` and `.chd` (made in DVD mode) |
| **NES** | `.nes` |
| **Game Boy and Game Boy Color** | `.gb`, `.gbc` |
| **Doom** | `.wad` from Doom, Doom II or Final Doom |
| **Quake** | `pak0.pak` and `pak1.pak`, and the two mission packs |

- A `.zip` file is fine for small games. Unpack `.7z` and `.rar` files, and zip files with big games, first.
- One file can be up to 2 GB.
- Game Boy Advance, Super Nintendo, Nintendo 64, DS and Sega games don't work.

### PlayStation games: make a .chd file

`.bin`, `.cue` and `.iso` PlayStation files **don't work** until you turn them into one `.chd` file. The free tool **chdman** does this. It comes with [MAME](https://www.mamedev.org/).

Put `chdman.exe` in the same folder as your game. Open that folder, type `powershell` in the address bar at the top and press Enter. Then type this, with your own file names:

```powershell
.\chdman.exe createcd -i "My PS1 game.cue" -o "My PS1 game.chd"
```

Does the game have more than one disc? Make one `.chd` for each disc. Each disc gets its own line in the list. When the game asks for the next disc, save inside the game, then start the next disc from the list.

### The PlayStation BIOS

This is the start-up software of a real PlayStation. Some games start without it, but many need it, so add it once.

It is one file of exactly **512 KB**, often called `scph1001.bin`. The installer knows these versions and checks what's inside, so the file name doesn't matter: **SCPH1001, SCPH5500, SCPH5501, SCPH5502, SCPH7001 and SCPH101**.

You add it the same way as a game, in the next steps. PSP games don't need a BIOS.

## Step 13. Connect to the car again

Do [steps 4 to 7](#step-4-switch-the-car-on) again: switch the car on, plug the cable in, unlock the car and click **Find car**. The car locks itself every time iDrive restarts.

## Step 14. Choose your games

Click **3 Your games** at the top, then **Choose files...**.

<img src="guide/your-games.png" alt="Click Your games, then Choose files" width="760">

A new window opens. Go to the folder with your games. Click a game, or hold **Ctrl** and click to pick more than one **(1)**. Pick your PlayStation BIOS here too. Then click **Open (2)**.

<img src="guide/choose-files.png" alt="Pick your games, then click Open" width="760">

This window only shows the types of files that can work, so you won't see `.cue` files. Nothing goes to the car yet.

**Want to add a whole folder at once?** Click **Choose folder...** instead.

<img src="guide/your-games-folder.png" alt="Click Choose folder" width="760">

Click the folder with your games **(1)**, then **OK (2)**. The installer also looks in the folders inside it.

<img src="guide/choose-folder.png" alt="Click your games folder, then OK" width="440">

You can't drag files into the installer. Use the buttons.

## Step 15. Add them to the car

The installer checks every file first. Untick anything you don't want, then click **Add ticked games to the car**.

<img src="guide/games-checked.png" alt="Click Add ticked games to the car" width="760">

If you chose a folder, it may have other files in it. A file that doesn't work is grey and can't be ticked. Under it, the installer says why. Scroll down in the list to see them all.

<img src="guide/games-rejected.png" alt="A .cue file that can't be added, with the reason" width="760">

Wait while the games are copied. Big games take a while. **Don't unplug the cable.**

<img src="guide/games-adding.png" alt="Copying your games to the car" width="760">

It's finished when it says **Added to the car**.

<img src="guide/games-added.png" alt="Added to the car" width="760">

## Step 16. Play them

You **don't need to restart iDrive** this time. Open **My Vehicle**, **Game Room**, **Play**. Your games are further down in the same list, with the console's name in front. (The installer says they are marked with a `*`, but this list shows the console's name instead.)

<img src="guide/car-list-own.png" alt="Your own games in the list, starting with PS1 and PSP" width="560">

Every game is different: some may not start, run slowly or look wrong. Big 3D PSP games show about 15 pictures a second. The first time you play a PSP game there are a few short pauses.

## See or remove your games

Connect as in step 13 and click **3 Your games**. Click **Show games on the car**.

<img src="guide/games-on-car.png" alt="Click Show games on the car" width="760">

To remove a game, tick it, click **Remove ticked** and then **Confirm**. Your saves stay on the car, so you can add the game again later.

<img src="guide/games-remove.png" alt="Tick a game, then click Remove ticked" width="760">

**Delete save states** deletes the save states of all NES, Game Boy and PlayStation games at once. Saves you made inside the games stay.

# Something went wrong?

The installer tells you what happened and what to do. Do what the box says, then click the blue button.

<img src="guide/locked.png" alt="A box that says what is wrong and what to do" width="760">

**In the installer**

| What it says | What to do |
| --- | --- |
| **No cable or car Wi-Fi found** | Push both ends of the cable in firmly. Check that the car is switched on. Wait a minute and try again. |
| **The car isn't answering** | Check the cable and that the car is switched on. Turn off any VPN. If Windows asks about networks, click **Allow**. |
| **Your car is still locked** | Do step 6 again, then click **Try again**. The car locks itself every time it's switched off or iDrive restarts. |
| **The car didn't accept the password** | Another tool unlocked your car. Click **For experts** on the first page and type that tool's password in **Root SSH password**. |
| **Couldn't tell your screen size** | Click **For experts**, choose your screen size and click **Check car**. |
| **Your iDrive version isn't supported yet** | Game Room doesn't work on your car yet. Nothing was changed. Send us diagnostics (below) if you want it supported. |

This is where **For experts** is. The red boxes show the password, the screen size and **Check car**.

<img src="guide/experts.png" alt="The password and the screen size under For experts" width="760">

**In the car**

| What happens | What to do |
| --- | --- |
| Game Room isn't in **My Vehicle** | Restart iDrive again (step 9). Still not there? Install it again (steps 4 to 9). |
| The controller does nothing | Use a **wired** Xbox One or Xbox Series controller with a cable that also carries data. Unplug it, plug it back in and choose **Play** again. |
| Your own game isn't in the list | Leave the list with **B** and choose **Play** again. Then check it with **Show games on the car**. |
| A PlayStation game doesn't start | Add your PlayStation BIOS (step 12). |
| **Not enough space on the car for a save state** | Click **Delete save states** in the installer. |
| A game hangs | Press **BACK** on the iDrive controller. If the screen stays stuck, restart iDrive (step 9). |

**The Bavarian app can't find the car?** Check the cable and that the car is switched on, wait a minute, then click **Enable SSH** again.

## Still stuck? Send us diagnostics

Connect as in step 13, then click **Get diagnostics** on the left.

<img src="guide/diagnostics.png" alt="Click Get diagnostics on the left" width="760">

**Untick Crash dumps of the games and the iDrive**, unless we ask for them. They can contain your contacts and addresses. Then click the blue **Get diagnostics** button.

<img src="guide/diagnostics-box.png" alt="Untick the crash dumps, then click Get diagnostics" width="760">

A new folder with **diagnostics** in its name is now on your Desktop. Keep it.

Open a [new issue](../../../issues/new) and write:

- your car's model and year
- the game, and what went wrong
- that you have the diagnostics

**Don't put the diagnostics folder in the issue.** Anyone can read an issue, and the car's logs can contain private details. We'll tell you how to send it privately.

Never post your VIN, your address or a password either. The Bavarian app shows your car's VIN, so cover it before you post a picture of it.

# Later: update or remove Game Room

**Update:** download the new installer (step 1) and do steps 4 to 9 again. Your own games and saves stay on the car.

**Remove:** connect as in step 13, then click **Uninstall everything** on the left.

<img src="guide/uninstall.png" alt="Click Uninstall everything on the left" width="760">

Click **Confirm**. This removes only Game Room and its included games. Your saves and your own games stay on the car. To delete your own games too, [remove them](#see-or-remove-your-games) first.

<img src="guide/uninstall-yes.png" alt="Click Confirm" width="760">

Then restart iDrive (step 9).

---

The pictures show an example, not a real car. The iDrive page and the Windows boxes are drawings, so yours can look a little different.

BMW, iDrive, PlayStation, PSP and Xbox are trademarks of their owners. This project isn't affiliated with or endorsed by any of them.
