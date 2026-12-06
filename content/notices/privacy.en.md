---
title: Privacy
description: What this site keeps of its readers and of the letters they send, why, for how long and who sees it.
---
This site is run by Pavel Paranin, Prague, Czechia. Write to <pavel@paran.in> about anything here.

I keep little. The statistics hold no IP address; only the security logs below keep one. This page says what I keep,
why, for how long and who sees it.

## When you read the site

The web page, the markdown and manual versions, and the SSH terminal all count readers the same way.

**What is recorded for each page you read or file you fetch:**

- the time, and the page, its language and the format (web, markdown, manual, terminal);
- the site you came from (its name only), or the page of this site you came from, and the `utm_` tags of a link, if it
  has any;
- your country and city and the network you came through (its number and its owner's name), looked up from your IP
  address in DB-IP's free database;
- the kind of program you read with (browser, terminal, search crawler, and so on), and its name if it is a known
  crawler or a known terminal program, as curl;
- a code for the day: a scrambled value made from your IP address (the part of it that names your connection: all of
  an IPv4 address, the first half of an IPv6 one) and your program's name, with a key made fresh each day and never
  saved. Tomorrow the same reader gets a different code, so nobody can follow you from one day to the next, me
  included;
- over SSH also: the terminal's size, how long the session lasted, how many pages it showed, which command you ran (by
  its kind, not what you typed), whether a search found nothing, one, a few or many results, which step of the contact
  form you reached, whether a copy worked, and your terminal's light or dark theme.

**What is never recorded in these statistics:** your IP address, anything you type (search words, commands, the words
of a letter), your SSH user name, the name of a program I do not know, the address of a page that does not exist.

**Why:** to learn which pages are read, from where, and by which kind of reader, so I can improve the site. This is my
legitimate interest (GDPR Art. 6(1)(f)). It takes little from you: no cookies, no tracking script, no fingerprinting,
nothing sent to any other company.

**How long:** 180 days, then deleted.

**Opt out:** send `Sec-GPC: 1` or `DNT: 1` in your browser (Global Privacy Control, or Do Not Track), or set
`SetEnv DO_NOT_TRACK=1` in your SSH configuration. Each page you read is then still recorded as a single event, with
the time, the page, its language and format, the site you came from, the `utm_` tags and the kind of your program and
its known name, but with no code for the day, no country, no city and no network.

## Security logs

The server logs each SSH connection, refused connection and error, with the full IP address. For SSH sessions it also
logs the user name you typed. The web part writes no log of visits. This is so I can find and stop abuse and a
break-in. It is my legitimate interest too. Kept 180 days, then deleted.

## When you write to me

The contact form, on the page or in the terminal, sends me what you fill in: your mail address and message (required),
and, if you give them, your name, what the letter is about, a salary bracket and its currency. With them the server
keeps the time the letter came and whether you wrote on the page or in the terminal. Nothing else is kept: no IP
address, no browser details. Writing is your choice; without a mail address I cannot answer.

- **Why:** to read and answer you. You ask for this by writing, and the basis is your request (Art. 6(1)(b), steps at
  your request before a possible contract; for any other letter, my legitimate interest in answering).
- **Who gets it:** only me. The letter is stored on the server, and delivered to me through a Telegram bot, so
  Telegram handles it too. Telegram's company is outside the EU and may process the letter there, where no EU
  adequacy decision covers it; this transfer rests on your request to reach me (Art. 49(1)(b)). If you would rather
  it did not pass through Telegram, write to <pavel@paran.in> instead.
- **How long:** one year, then deleted, on the server and in Telegram. Ask earlier at <pavel@paran.in> and I delete it
  sooner.
- **Protection against floods:** to stop a bot from filling the form, the server remembers, in memory alone and for up
  to an hour, the connection you wrote from (your IP address, or the first half of an IPv6 one) and a scrambled code of
  your wording. It is never written to disk.

I do not use a letter's words for anything else, and I do not add you to any list.

## Where it is kept

On a server rented from Hetzner, in Germany. Mail to <pavel@paran.in> is forwarded by Namecheap to my Gmail, so
Google keeps it. Apart from Telegram, which delivers letters to me, and Namecheap and Google, which carry my mail, I
share it with no one.

## Cookies and the like

The site sets no cookie. Its script keeps in your browser alone your choice of theme and of the vim keys, and, for the
tab you read in, the words you search for; none of it is ever sent to the server. The site loads nothing from another
site, so no other company learns that you came.

## Your rights

You may ask me to show, correct or delete what I hold about you, to send it to you in a common file format, to limit
its use, or to stop using it; you may object
to the statistics and the logs. For letters, write to me. For the statistics I cannot find your events later, since I
cannot tell which code was yours, so I can only tell you what the site records, which is this page. You may also
complain to the Czech data protection office, Úřad pro ochranu osobních údajů, Pplk. Sochora 27, 170 00 Praha 7,
[uoou.gov.cz](https://uoou.gov.cz), or to the authority of the country you live in.

I make no decision about you from this data, and I do not sell or share it.

## Credits

IP location data by [DB-IP](https://db-ip.com), CC BY 4.0.
