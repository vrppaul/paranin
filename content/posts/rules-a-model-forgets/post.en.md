---
id: 2
title: The rule a model forgets
description: Why I check my agent's rules with code, and why every finding has "send" and "hold" buttons.
status: published
published: 2026-12-09T12:00+01:00
tags: [claude-review, agents, code-review]
releases: [1.9.0, 1.9.1]
---
> Never write single-line proxy functions unless necessary.
>
> From my agent's rules

This line sits in a file my agent reads at the start of every session. A function that only passes a call on gives the reader nothing and hides what really happens. The agent knows the rule, can retell it and explain why it exists. And it still writes such functions:

```python
def load_user(user_id):
    return repository.get(User, user_id)
```

Models hold rules well, but not a hundred percent. The longer the session and the more rules there are, the more often one slips through. I find such a function in review, tell the agent "remove the proxy", it removes it, and an hour later it writes a new one. Deterministic code does not err like that: a rule written in code finds every violation in every diff, however many rules lie beside it.

## 1. Why not just a script

My first thought: write a linter that finds all such functions and blocks the commit. But not all proxies are equally bad.

```python
def send_alert(text):
    return telegram.send(ALERTS_CHAT, text)
```

Formally this is a proxy too: it passes the call on and fills in one value. But it gives a name to a notion the call lacks, "alert", and I would keep it. That is what the words "unless necessary" in the rule mean. The script does not know where the line runs. A person sees it, looking at the actual line.

So both are needed: a script that finds every candidate, and a person who decides which of the findings go to the agent.

## 2. Rules in claude-review

[claude-review](https://github.com/vrppaul/claude-review) opens an agent's changes in the browser: I read the diff, comment on lines and send the agent a round of remarks.

Since version 1.9.0 the review has rules. A rule reads the added lines and underlines what breaks it, as an editor does. At the edge of the line there is a mark with the rule's name, and a click opens a card: what is wrong and why.

![A diff in claude-review with load_user and send_alert underlined, and the card of the rule "Passes its call on" open for load_user: "Goes with round" pressed, "Not useful" beside it.](1-finding.png)

What a rule's findings do is chosen in the settings, once for all reviews:

- **Send:** the findings go to the agent with my round by themselves;
- **Show:** the findings are visible on the line, and go to the agent only if I send them by hand;
- **Off:** the rule stays silent.

![The settings of claude-review: the rules on added lines for JavaScript and TypeScript and for Python, each set to Send, Show or Off; "Passes its call on" is on Send for Python.](2-settings.png)

In 1.9.1 the rules were split by language: the proxy rule for Python and for TypeScript are set separately. And the finding's card got buttons: send the finding even if the rule only shows; hold it even if the rule sends by itself; hide it if it is useless.

I keep the proxy rule on Send: almost every finding of it is right, and the agent gets them without me. And when `send_alert` turns up, I hold that finding on its card, and one exception is no reason to turn the rule off.

Where this leaves us:

| Problem | Solution |
|---|---|
| A model sometimes forgets a rule from its instructions | Code checks the rule, in every diff |
| Not every violation is bad | The finding is visible on the line, a person decides |
| Some rules have no exceptions, others do | Each rule has its own mode: Send, Show or Off |
| An exception in one particular place | Buttons on the card: send, hold, hide |

## 3. Who wrote this line

The second thing from 1.9.0 is smaller, but I use it every day. I read a diff, see a strange piece next to the change and want to know where it came from. I used to ask the agent who wrote it and why. The agent went to git, read the history and retold it, and I waited.

Now the file header has a commit icon. It turns on a column before the line numbers: who last changed the line, how long ago, and the commit's title. A click opens the history of those lines, from the newest commit to the oldest, with each commit's message and what it changed in them.

![A column before the line numbers with each line's last commit and its age, and the history of lines 14 and 15 open on a commit that changed WINDOW and LOCKS_TO_REPORT.](3-blame.png)

The answer is already on screen and the agent need not be interrupted: it keeps working while I find out myself.

claude-review installs with one command:

```bash
npx skills add vrppaul/claude-review -g -y
```
