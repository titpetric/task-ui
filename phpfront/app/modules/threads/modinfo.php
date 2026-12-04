<?php

// @startup

$module = new Task\Module;
$module->setName("taskui/threads");
$module->setTitle("Threads");
$module->setDescription("The notes a reader writes, each thread a conversation with the agent");
$module->setIcon("note");
$module->enableSideBar();
$module->setSideBarHref("/threads");
$module->setSideBarRule("");
$module->setTables([
	"thread",
	"comment",
	"thread_participant",
	"comment_event",
	"thread_artifact",
	"live_session",
	"live_turn",
	"note",
	"note_event",
	"note_participant",
]);

return $module;
