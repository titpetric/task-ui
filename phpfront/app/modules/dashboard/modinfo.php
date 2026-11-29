<?php

// @startup

$module = new Task\Module;
$module->setName("taskui/dashboard");
$module->setTitle("Dashboard");
$module->setDescription("The page the instance opens on: the latest work of every workspace and user");
$module->setIcon("grid");
$module->enableSideBar();
$module->setSideBarHref("/");
$module->setSideBarRule("");
$module->setTables([]);

return $module;
