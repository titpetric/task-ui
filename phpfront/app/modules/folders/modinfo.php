<?php

// @startup

$module = new Task\Module;
$module->setName("taskui/folders");
$module->setTitle("Projects");
$module->setDescription("Projects and folders under /f: a workspace, a project, a folder and its jobs");
$module->setIcon("folder");
$module->enableSideBar();
$module->setSideBarHref("/f");
$module->setSideBarRule("");

return $module;
