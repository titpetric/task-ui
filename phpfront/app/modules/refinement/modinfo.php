<?php

// @startup

$module = new Task\Module;
$module->setName("taskui/refinement");
$module->setTitle("Refinement");
$module->setDescription("Refine a design through a thread of comments, each one a Claude run");
$module->setIcon("prompt");
$module->enableSideBar();
$module->setSideBarHref("/refinement");
$module->setSideBarRule("module");
$module->setSideBarNeeds("claude");
$module->setTables(["refinement_artifact", "refinement_comment", "refinement_correction", "refinement_thread"]);

return $module;
