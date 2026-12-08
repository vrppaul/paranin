---
title: Privacy
description: What this site keeps of its readers and of the letters they send, why, for how long and who sees it.
---
Pavel Paranin, Prague, Czechia, runs this site. Write to <pavel@paran.in> about anything here.

## Statistics

For each page you read, the site records which page, in which format, where you came from, your country, city and
network, and the kind of program you read with; on the web, also how long the site took to answer. In the terminal
(`ssh paran.in`) it also records your terminal's size and theme and what you do there, such as a command or a search,
never what you type.

The site groups your pages into a visit, which ends after 30 minutes without a page, at the end of the UTC day, or as
your terminal session closes. For each visit it notes the first and last page, how many pages, how long it lasted,
whether you sent a letter, and a guess whether a person or a program read.

The statistics keep no IP address. The site looks up your country, city and network from it, and makes of it (of an
IPv6 address, its /64 block) and your program's name a code for the day: a keyed hash under a key that lives only in
the server's memory and is replaced each UTC day. So you count once a day, and nobody can follow you from one day to
the next. If your browser sends Do Not Track or Global Privacy Control, or your SSH client sets `DO_NOT_TRACK=1`, the
site still records the page, where you came from and your program, and on the web the answer time, but makes no code
and looks up no country, city or network: your pages on the web then form no visit, while a terminal session is still
one.

Each night my home server also counts totals from these records: pages read per page, per country and per kind of
program, which crawlers were answered, readers per day and per kind of program, and visits per day by that guess. A
total holds no reader's code and tells no reader from another.

**Why:** to learn what is read and improve the site; my legitimate interest (GDPR Art. 6(1)(f)). **Kept:** each record
180 days, the totals 13 months.

## Security logs

The site over SSH logs no IP address. A connection that never reaches the résumé, such as a bot's probe, is written
with its address and the user name it tried to a file in the server's memory. The web's proxy writes each refused or
failed request, such as a 404, to another such file, with its address, the page asked for and the program's name.
These files never reach a disk: newer lines replace older ones as they fill, and a reboot of the machine wipes them.
Before their lines leave the server, each address becomes a code for the day, with its country, city and network. The
server holds a letter's IP address in memory for up to an hour. Apart from the site, the server's administration log,
of logins to its own SSH port and of `sudo`, keeps the address of everyone who tries to log in there whole; of these
lines, my home server gets only a successful login's address whole.

**Why:** to stop abuse; my legitimate interest. **Kept:** 180 days.

## Letters

The contact form sends me your mail address and message, which I need to answer you, and anything else you fill in.

**Why:** to answer you; steps at your request before a possible contract (Art. 6(1)(b)), or my legitimate interest in
answering. **Kept:** one year.

## Who else gets it

Hetzner hosts the server. The statistics and the logs also go to my own server at my home in Czechia, which collects
the logs of all my servers; nobody else runs it. Telegram delivers letters to me; its company is outside the EU, where
no EU adequacy decision covers it, and the transfer rests on your request (Art. 49(1)(b)). Mail to <pavel@paran.in>
passes through Namecheap and Google, which may process it in the US under the EU-US Data Privacy Framework.

## Your rights

You may ask me to show, correct, delete or send you your data, or to limit its use, and you may object to the
statistics and the logs at any time (Art. 21). You may complain to a data protection authority. The site guesses
whether a person or a program read, for the statistics alone; that guess decides nothing about you.

## Credits

IP location data by [DB-IP](https://db-ip.com), CC BY 4.0.
