---
permalink: false
id: songs
kicker: "9"
title: Songs
order: 10
codeLang: downstage
codeLabel: downstage
code: |-
  SONG 1: The Stagehand's Lament

  JIM
    Under the lights we never stand,
    behind the curtain, close at hand.

  SONG END
---
Songs wrap a block of theatrical content between `SONG` and `SONG END`.

Numbering and titles are optional. The contents can include dialogue, verse,
and stage directions. Inside a song, lines indented as verse are sung and lines
that are not indented are spoken.

A song ends at `SONG END`, not at the end of its scene, so a number that plays
across a scene change can carry on past the next scene heading. It must end
before the next act.
