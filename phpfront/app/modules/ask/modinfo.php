<?php

// @startup

$module = new Task\Module;
$module->setName("taskui/ask");
$module->setTitle("Ask");
$module->setDescription("Answers from a workspace's ask index, each with the file and line behind it");
$module->setIcon("magnifier");
$module->enableSideBar();
$module->setSideBarHref("/ask");
$module->setSideBarRule("workspace/view");
$module->setTables([]);

return $module;
