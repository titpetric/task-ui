<!DOCTYPE html>
<html lang="en">
{eval $data = $chrome}
{include components/head.tpl}
<body data-roles='{chrome.roles}' data-workspaces='{chrome.workspaces}'{if $chrome.user} data-me="{chrome.user.name}"{/if}{if $chrome.can['artifact/edit']} data-upload="{chrome.upload}" data-artifact-edit{/if}{if $chrome.can['project/edit']} data-file-edit{/if} data-user-menu="{if $chrome.can['user/edit']}edit{elseif $chrome.can['user/view']}view{/if}">
{if $chrome.user}
<a class="skip-link" href="#main">Skip to content</a>
{eval $data = $chrome}
{include components/header.tpl}
	<div class="shell{if $chrome.rail} has-rail{/if}">
		<div class="menu-backdrop" id="menu-backdrop"></div>
		<aside class="side" id="side">
{if $chrome.workspacesOnly}{eval $data = $chrome.workspacePicker}
{include components/sidebar-workspaces.tpl}
{else}{eval $data = $chrome.workspacePicker}
{include components/sidebar-workspace-picker.tpl}
{eval $data = $chrome.sidebar}
{include components/sidebar-menu.tpl}
{eval $data = $chrome.folders}
{include components/sidebar-folders.tpl}
{/if}		</aside>
		<main id="main" tabindex="-1">
{eval $data = $chrome}
{include components/crumbs.tpl}
{include components/alerts.tpl}
{content|raw}
		</main>
{if $chrome.rail}
{eval $data = $chrome.recents}
{include components/recents.tpl}
{/if}
	</div>
{include components/dialog.tpl}
{include components/confirm.tpl}
{include components/voice.tpl}
{else}
	<header class="top login-top">
		<h1><a href="{base}/"><span>TaskUI</span>{include components/logo.tpl}</a></h1>
	</header>
{content|raw}
{/if}
	<div class="toasts" id="toasts" role="status" aria-live="polite"></div>
{eval $data = $chrome}
	<script src="{data.assets}/theme/ext/xterm.js?v={data.assetVersion}" defer></script>
	<script src="{data.assets}/theme/ext/addon-fit.js?v={data.assetVersion}" defer></script>
	<script src="{data.assets}/theme/ext/d3.min.js?v={data.assetVersion}" defer></script>
	<script src="{data.assets}/mdedit/mdedit.global.js?v={data.assetVersion}" defer></script>
	<script src="{data.assets}/theme/task-ui.js?v={data.assetVersion}" defer></script>
	<script src="{data.assets}/theme/voice/orbs.js?v={data.assetVersion}" defer></script>
	<script src="{data.assets}/theme/voice/voice.js?v={data.assetVersion}" defer></script>
{foreach $data.scripts as $script}	<script src="{script}" defer></script>
{/foreach}</body>
</html>
