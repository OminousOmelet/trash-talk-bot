# Trash Talk Bot
## A program for generating trash talk responses for bot-controlled opponents in an arena-style fps game.

## Description
This is a program for generating various "trash talk" responses for bot-controlled opponents in an arena-style fps game (such as Quake or Unreal Tournament) based on the outcome of engagements. It listens to a specified address for formatted results, which should be sent to it whenever there is a kill. Based on the results, it prints a trash talk message to the console. By default, these messages are fetched from a list of predefined messages (which can be easily modified). It can also optionally generate a pre-promted LLM response.

## Motivation
My inspiration for this project came from my time playing arena shooters in the 90s, where bot opponents had various canned responses, giving them a sense of personality and making the game more engaging. I don't see this in many modern games, so I wanted to create a simple program to simulate it.

## Quick Start
This guide is for use on Linux. Simply download the "TrashTalkbot.zip" and unzip the folder, which contains the executable and the "bot_lines.json" file. First, lauch the executable once so it creates a ".env" file, then kill it. In this new file, you can optionally set "LLM_API_KEY" and "LLM_MODEL" variables needed for using the 'ai' response generation. You can also set the address that you will send engagement results from (default is a simple port).

## Usage
Engagement results should be text sent to the address specified in the ".env" file whenever there is a kill. This text should be formatted as 4 sections separated by commas: 
```
"<player who survived>,<player who was killed>,<weapon used>,<remaining health of the player who survived>"
```
- The program will fetch a canned response based on information.
- You can edit the "bot_lines.json" file to add or modify responses.
- Alternatively, you can generate an LLM response (assuming you have set "LLM_API_KEY" and "LLM_MODEL" in the ".env" file), by adding 'ai' as a 5th section to the results above.
- Here is an example, assuming the programm is running on the same machine as the game server:
- ```
  echo "john,doe,knife,100,ai" | nc -N localhost :42069"
  ```

## Contributing

### Clone the repo:
```
git clone https://github.com/OminousOmelet/trash-talk-bot
cd trash-talk-bot
```

### Make changes and test
> You can make changes to the code and test them from the root:
```
go run .
```
test the result handling by sending results from a separate terminal:
```
echo "<engagment result>" | nc -N localhost :42069
```

### build and replace existing archive
- delete the existing "TrashTalkBot.zip" file
- make sure you have 'zip' installed
- make a directory called "TrashTalkBot" in the root
- copy "bot_lines.json" into the "TrashTalkBot" directory
- from the root, run:
```
go build
zip -r TrashTalkBot.zip TrashTalkBot
```
-delete the "TrashTalkBot" directory and its contents

### Submit a pull request

If you'd like to contribute, please fork the repository and open a pull request to the `main` branch.
