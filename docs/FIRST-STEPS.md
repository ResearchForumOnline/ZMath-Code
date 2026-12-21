# Your first five minutes with ZMath Code

## Pick your starting point

| I want to… | Start here |
| --- | --- |
| Try one line | Open ZMath Code Studio and choose **New here? Try one line of code**. |
| Have a lesson | Open PowerShell or a system terminal and type `zmath learn`. |
| Type my own code | Open PowerShell or a system terminal and type `zmath shell`. |
| Build a website | Type `zmath studio`, choose Website and look for Garden in the code. |
| See the short guide again | Type `zmath guide` at your system prompt. |

Every activity here works without an AI account or server. If you have no installed copy, the [browser playground](https://researchforumonline.github.io/ZMath-Code/) has the same practice area as Studio.

## 1. Know which box to type in

**In PowerShell or your usual terminal**, type the following and press Enter.

~~~text
zmath shell
~~~

**When you see `zmath>`**, type just a line of code. Do not copy the prompt. Try each line below and press Enter after it.

~~~text
2 + 3
print("Hello!")
let score = 7
score * 6
~~~

You should see 5, then Hello!, then OK, then 42. The word `let` gives a number a name. The star means multiply. Change the score with `score = 8`. Try `score * 6` again.

**Stuck?** Type `help`. You can try `learn` and press Enter to go through all five lessons. The examples run separately from your practice program. Type `done` to leave the lessons early.

## 2. Keep your work

At `zmath>`, type these one at a time.

~~~text
show
folder
save game.zm
exit
~~~

The shell turns your steps into a real program, including a line called `fn main():` at the top. It wraps calculations in `print` so you can see their results when you run the file. **Save before you exit.** If the file exists, pick a new name. Type `folder` to see the full folder path.

Back in PowerShell or your usual terminal, in that folder, type

~~~text
zmath run game.zm
~~~

To make a portable build and run it, use

~~~text
zmath build game.zm -o game.zmb
zmath run game.zmb
~~~

A .zm file is editable text. A .zmb file contains instructions for the ZMath interpreter.

## 3. Make the computer repeat a step

Start `zmath shell` again. Type `for i in range(3):` and press Enter. The dots mean the shell is waiting for the inside of the loop. It adds four spaces for you. Type `print(i)` and press Enter twice. You will see 0, 1 and 2. Try changing 3 to 5. To leave an unfinished block, type `cancel`.

## 4. Try the six symbols

At `zmath>` try `z5(1)`, then `~z5(1)`. These show a word and its mirror. To get just the number, type `value5(~z5(1))`. You should see 30. Change the 1 to 2. Can you predict the result?

## 5. Build something you can see

Open Studio. Click **Website**. Find Garden in the editor and change it to a name you like. Click **Run**. Use **Phone width** to try the smaller view. Choose **Save project** to download a ZIP before closing. Choose **App** to try a paint calculator or **AI chip** to run a local simulation.

## Small fixes

| What happened? | What to do |
| --- | --- |
| PowerShell cannot find zmath | Reopen PowerShell after installing. If needed use the full path printed by the installer. |
| I see `zmath>` and want to run a file | Save your practice lines, type `exit`, then use `zmath run game.zm` in the same folder. |
| My program has a mistake | The last failed entry was left out. Type `show` to see what was kept. |
| I want to go back one step | Type `undo`. Use `reset` to clear the whole practice program. |
| I am ready to write functions | Use Studio or a .zm file. The practice terminal already supplies the main function. |
| I want to use my own server | Follow the [SSH guide](SSH.md). It is optional. |

The terminal replays the current draft in a fresh interpreter each time. It shows only new output. Each run has a budget of five million units. There is a 1 MiB limit on both source and output, and up to 4,096 practice entries. For larger programs, save a file and use `zmath run`. Only an explicit terminal command can save the practice file. The language has no command to reach the shell, filesystem or network.
