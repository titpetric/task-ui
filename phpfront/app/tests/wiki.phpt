name: wiki
description: A wiki page is titled by its first heading, only a markdown file inside the wiki is a page, and its relative links point into the wiki.
---
<?php

require "ext/autoload.php";
require "modules/wiki/mod_wiki.php";

// The title is the first heading the page opens with, else its path.
echo mod_wiki::title("# Hello\n\nbody", "x.md"), "\n";
echo mod_wiki::title("plain\n# not the title", "path/page.md"), "\n";

// A page is a markdown file under the wiki and no path that leaves it.
echo (int)mod_wiki::valid("a/b.md"), (int)mod_wiki::valid("a/../b.md"), (int)mod_wiki::valid("x.txt"), "\n";

// A relative link points into the wiki; an absolute or scheme one stays.
echo mod_wiki::relink("[a](b.md) [c](https://x.example) [d](/abs)", "/w/ws/wiki/"), "\n";
---
Hello
path/page
100
[a](/w/ws/wiki/b.md) [c](https://x.example) [d](/abs)
