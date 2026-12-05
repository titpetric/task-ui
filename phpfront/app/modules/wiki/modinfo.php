<?php

// @startup

$module = new Task\Module;
$module->setName("taskui/wiki");
$module->setTitle("Wiki");
$module->setDescription("The agent-written knowledge base of a workspace, read only");
$module->setIcon("note");
$module->setTables([]);

return $module;
