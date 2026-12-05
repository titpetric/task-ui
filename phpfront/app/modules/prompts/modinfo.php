<?php

// @startup

$module = new Task\Module;
$module->setName("taskui/prompts");
$module->setTitle("Prompts");
$module->setDescription("The prompt files task-ui composes into a run's context");
$module->setIcon("file");
$module->setTables([]);

return $module;
