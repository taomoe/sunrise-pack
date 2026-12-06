# Third-party notices

`mods/` is not part of this repository (see `pack/README.md`, "Where mods come
from"). The mods the pack is built with are native Rust mods for Sunrise; some of
them are ports of existing Minecraft mods. In those ports the code is rewritten
against Sunrise's mod API (no Java is included), but where a port carries assets,
translations or a licence from the original, that licence still applies. Each mod
keeps its own LICENSE / NOTICE; this file is the overview of what the pack uses.

| mod | upstream | licence |
| --- | --- | --- |
| `appleskin` | AppleSkin by squeek502 — https://github.com/squeek502/AppleSkin | Unlicense (original), MIT (port) |
| `armorhud` | Armor HUD by BerdinskiyBear / uku — https://github.com/uku3lig/armor-hud | MIT |
| `betterpingdisplay` | Better Ping Display by Quintinity | MIT |
| `bridgingmod` | Bridging Mod by CG360 | MIT |
| `invmove` | InvMove by PieKing1215 | LGPL-3.0-only |
| `jade` | Jade by Snownee — https://github.com/arismoko/Jade-Sunrise | CC-BY-NC-SA-4.0 |
| `account_changer_android`, `fpshud`, `frontier`, `sunnyf3`, `sunnymods`, `sunrise-tweaks`, `supercam`, `touch_android` | original work for Sunrise | MIT |

Notes:

- **Jade** is CC BY-NC-SA 4.0: attribution, non-commercial use and
  share-alike. A distribution that includes it is bound by that licence.
- **InvMove** is LGPL-3.0-only.
- Assets that come from the original mods (icons, sounds, language files) are
  named in each mod's NOTICE.
- `mods/create-sunrise/` lives in its own repository and is fetched by
  `pack/fetch.py`; see its own LICENSE and THIRD_PARTY_NOTICES.md.
- No Minecraft, Mojang, or Sunrise game assets and no original game jars are
  included. The jars named by the mods' `[[jar]]` layers are downloaded from
  Modrinth by SHA-512 at build time.

Sunrise itself is MIT licensed: https://github.com/sunrise-org/sunrise
