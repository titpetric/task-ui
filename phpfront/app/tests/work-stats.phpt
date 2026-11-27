name: Threads\Work::stats
description: >
  A run's context line names the tokens it read, cached and wrote, and how many
  tools it called.
---
<?php

$events = [
    ["kind" => "tool_use"],
    ["kind" => "tool_use"],
    ["kind" => "result", "input" => 32000, "output" => 1200, "cached" => 24000, "cost" => 0.04],
];

echo Task\Threads\Work::stats($events), "\n";
---
32.0k in, 24.0k cached, 1.2k out, $0.04, 2 tool calls
