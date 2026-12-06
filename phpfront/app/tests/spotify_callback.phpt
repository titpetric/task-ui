name: spotify_callback
description: The callback page hands the browser to the finish route with the code and state alone, escaped and bounded.
---
<?php

require "ext/autoload.php";
require "modules/user/mod_spotify_callback.php";

$next = mod_spotify_callback::next(["code" => 'a"><script>', "state" => "s1", "other" => "x", "error" => ["no"]]);

echo $next, "\n";

$doc = mod_spotify_callback::document($next);

echo strpos($doc, "http-equiv=\"refresh\"") !== false && strpos($doc, "<script>") === false ? "escaped" : "bad", "\n";

$long = str_repeat("a", mod_spotify_callback::MAX + 1);

echo strpos(mod_spotify_callback::next(["code" => $long]), "code=") === false ? "bounded" : "long", "\n";
---
/api/integrations/spotify/finish?code=a%22%3E%3Cscript%3E&state=s1
escaped
bounded
