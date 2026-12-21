<?php $_v=&$this->vars;?>
<div class="chat-shell">
	<aside class="chat-list">
		<div class="chat-list-top">
			<button type="button" class="btn btn-sm" data-new-thread title="Start a new thread"><i class="ic ic-plus" aria-hidden="true"></i> New thread</button>
		</div>
		<?php $_v['data_filters'] = $_v['data']['filters'];?>
<form method="get" action="<?php echo htmlspecialchars($_v['data_filters']['action'], ENT_QUOTES);?>
" class="<?php echo htmlspecialchars($_v['data_filters']['class'], ENT_QUOTES);?>
"<?php if($_v['data_filters']['htmx']){?>
 hx-get="<?php echo htmlspecialchars($_v['data_filters']['action'], ENT_QUOTES);?>
" hx-target="#runs-view" hx-select="#runs-view" hx-swap="outerHTML" hx-push-url="true"<?php }?>>
<?php if(!empty($_v['data_filters']['fields']))foreach($_v['data_filters']['fields'] as $_v['field']){?><?php if($_v['field']['type'] === "search"){?>
	<input class="<?php echo htmlspecialchars($_v['field']['class'], ENT_QUOTES);?>
" type="search" name="<?php echo htmlspecialchars($_v['field']['name'], ENT_QUOTES);?>
" value="<?php echo htmlspecialchars($_v['field']['value'], ENT_QUOTES);?>
" placeholder="<?php echo htmlspecialchars($_v['field']['placeholder'], ENT_QUOTES);?>
" aria-label="<?php echo htmlspecialchars($_v['field']['aria'], ENT_QUOTES);?>
"<?php if($_v['field']['shortcut']){?>
 aria-keyshortcuts="<?php echo htmlspecialchars($_v['field']['shortcut'], ENT_QUOTES);?>
"<?php }?><?php if($_v['field']['title']){?>
 title="<?php echo htmlspecialchars($_v['field']['title'], ENT_QUOTES);?>
"<?php }?> spellcheck="false" autocomplete="off">
<?php }elseif($_v['field']['type'] === "select"){?>
	<label<?php if($_v['field']['labelClass']){?>
 class="<?php echo htmlspecialchars($_v['field']['labelClass'], ENT_QUOTES);?>
"<?php }?><?php if($_v['field']['id']){?>
 for="<?php echo htmlspecialchars($_v['field']['id'], ENT_QUOTES);?>
"<?php }?>><?php echo htmlspecialchars($_v['field']['label'], ENT_QUOTES);?>

		<select<?php if($_v['field']['id']){?>
 id="<?php echo htmlspecialchars($_v['field']['id'], ENT_QUOTES);?>
"<?php }?> name="<?php echo htmlspecialchars($_v['field']['name'], ENT_QUOTES);?>
">
<?php if($_v['field']['empty']){?>
			<option value=""><?php echo htmlspecialchars($_v['field']['empty'], ENT_QUOTES);?>
</option>
<?php }?><?php if(!empty($_v['field']['options']))foreach($_v['field']['options'] as $_v['option']){?>			<option value="<?php echo htmlspecialchars($_v['option']['value'], ENT_QUOTES);?>
"<?php if($_v['option']['selected']){?>
 selected<?php }?>><?php echo htmlspecialchars($_v['option']['label'], ENT_QUOTES);?>
</option>
<?php }?>		</select>
	</label>
<?php }else{?>
	<label<?php if($_v['field']['labelClass']){?>
 class="<?php echo htmlspecialchars($_v['field']['labelClass'], ENT_QUOTES);?>
"<?php }?><?php if($_v['field']['id']){?>
 for="<?php echo htmlspecialchars($_v['field']['id'], ENT_QUOTES);?>
"<?php }?>><?php echo htmlspecialchars($_v['field']['label'], ENT_QUOTES);?>
 <input<?php if($_v['field']['id']){?>
 id="<?php echo htmlspecialchars($_v['field']['id'], ENT_QUOTES);?>
"<?php }?> type="text" name="<?php echo htmlspecialchars($_v['field']['name'], ENT_QUOTES);?>
" value="<?php echo htmlspecialchars($_v['field']['value'], ENT_QUOTES);?>
"<?php if($_v['field']['list']){?>
 list="<?php echo htmlspecialchars($_v['field']['list'], ENT_QUOTES);?>
"<?php }?><?php if($_v['field']['placeholder']){?>
 placeholder="<?php echo htmlspecialchars($_v['field']['placeholder'], ENT_QUOTES);?>
"<?php }?> spellcheck="false" autocomplete="off"></label>
<?php }?><?php }?><?php if($_v['data_filters']['details']){?>
	<details class="<?php echo htmlspecialchars($_v['data_filters']['moreClass'], ENT_QUOTES);?>
"<?php if($_v['data_filters']['open']){?>
 open<?php }?>>
		<summary class="faint"><?php echo htmlspecialchars($_v['data_filters']['detailsLabel'], ENT_QUOTES); if($_v['data_filters']['detailed']){?>
 <span class="badge signal">on</span><?php }?></summary>
		<div class="<?php echo htmlspecialchars($_v['data_filters']['fieldsClass'], ENT_QUOTES);?>
">
<?php if(!empty($_v['data_filters']['advanced']))foreach($_v['data_filters']['advanced'] as $_v['field']){?><?php if($_v['field']['type'] === "select"){?>
			<label<?php if($_v['field']['id']){?>
 for="<?php echo htmlspecialchars($_v['field']['id'], ENT_QUOTES);?>
"<?php }?>><?php echo htmlspecialchars($_v['field']['label'], ENT_QUOTES);?>

				<select<?php if($_v['field']['id']){?>
 id="<?php echo htmlspecialchars($_v['field']['id'], ENT_QUOTES);?>
"<?php }?> name="<?php echo htmlspecialchars($_v['field']['name'], ENT_QUOTES);?>
">
<?php if($_v['field']['empty']){?>
					<option value=""><?php echo htmlspecialchars($_v['field']['empty'], ENT_QUOTES);?>
</option>
<?php }?><?php if(!empty($_v['field']['options']))foreach($_v['field']['options'] as $_v['option']){?>					<option value="<?php echo htmlspecialchars($_v['option']['value'], ENT_QUOTES);?>
"<?php if($_v['option']['selected']){?>
 selected<?php }?>><?php echo htmlspecialchars($_v['option']['label'], ENT_QUOTES);?>
</option>
<?php }?>				</select>
			</label>
<?php }else{?>
			<label><?php echo htmlspecialchars($_v['field']['label'], ENT_QUOTES);?>
 <input type="text" name="<?php echo htmlspecialchars($_v['field']['name'], ENT_QUOTES);?>
" value="<?php echo htmlspecialchars($_v['field']['value'], ENT_QUOTES);?>
"<?php if($_v['field']['list']){?>
 list="<?php echo htmlspecialchars($_v['field']['list'], ENT_QUOTES);?>
"<?php }?> spellcheck="false" autocomplete="off"></label>
<?php }?><?php }?>			<div class="<?php echo htmlspecialchars($_v['data_filters']['actionsClass'], ENT_QUOTES);?>
">
				<button class="btn btn-sm" type="submit"><?php echo htmlspecialchars($_v['data_filters']['submit'], ENT_QUOTES);?>
</button>
<?php if($_v['data_filters']['clear']){?>
				<a class="btn btn-sm" href="<?php echo htmlspecialchars($_v['data_filters']['clear'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['data_filters']['clearLabel'], ENT_QUOTES);?>
</a>
<?php }?>			</div>
		</div>
	</details>
<?php }else{ if(!empty($_v['data_filters']['hidden']))foreach($_v['data_filters']['hidden'] as $_v['hidden']){?>	<input type="hidden" name="<?php echo htmlspecialchars($_v['hidden']['name'], ENT_QUOTES);?>
" value="<?php echo htmlspecialchars($_v['hidden']['value'], ENT_QUOTES);?>
">
<?php }?>	<button class="btn" type="submit"><?php echo htmlspecialchars($_v['data_filters']['submit'], ENT_QUOTES);?>
</button>
<?php if($_v['data_filters']['clear']){?>
	<a class="btn" href="<?php echo htmlspecialchars($_v['data_filters']['clear'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['data_filters']['clearLabel'], ENT_QUOTES);?>
</a>
<?php }?><?php }?><?php if(!empty($_v['data_filters']['datalist']))foreach($_v['data_filters']['datalist'] as $_v['list']){?>	<datalist id="<?php echo htmlspecialchars($_v['list']['id'], ENT_QUOTES);?>
">
<?php if(!empty($_v['list']['values']))foreach($_v['list']['values'] as $_v['value']){?>		<option value="<?php echo htmlspecialchars($_v['value'], ENT_QUOTES);?>
"></option>
<?php }?>	</datalist>
<?php }?></form>


<?php if($_v['data']['chats'] && !$_v['data']['filtered']){?>

		<h3 class="section-title">Chats</h3>
		<ol class="timeline">
<?php if(!empty($_v['data']['chats']))foreach($_v['data']['chats'] as $_v['row']){?>			<?php $_v['data_row'] = $_v['row'];?>
<li class="<?php echo htmlspecialchars($_v['data_row']['className'], ENT_QUOTES);?>
">
	<a class="thread-open" href="<?php echo htmlspecialchars($_v['data_row']['href'], ENT_QUOTES);?>
" data-thread-id="<?php echo htmlspecialchars($_v['data_row']['id'], ENT_QUOTES);?>
"<?php if($_v['data_row']['selected']){?>
 aria-current="true"<?php }?>>
		<span class="thread-said"><?php echo htmlspecialchars($_v['data_row']['said'], ENT_QUOTES);?>
</span>
		<span class="thread-meta">
			<i class="ic ic-<?php if($_v['data_row']['kind'] == 'voice'){?>
mic<?php }elseif($_v['data_row']['kind'] == 'prompt'){?>
prompt<?php }else{?>
note<?php }?> thread-kind" role="img" aria-label="<?php echo htmlspecialchars($_v['data_row']['kind'], ENT_QUOTES);?>
"></i>
			<span class="faint" title="<?php echo htmlspecialchars($_v['data_row']['stamp'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['data_row']['ago'], ENT_QUOTES);?>
</span>
			<?php if($_v['data_row']['place']){?>
<span class="faint mono thread-place"><?php echo htmlspecialchars($_v['data_row']['place'], ENT_QUOTES);?>
</span><?php }?>
			<?php if($_v['data_row']['replies'] > 0){?>
<span class="faint thread-count" title="<?php echo htmlspecialchars($_v['data_row']['replies'], ENT_QUOTES);?>
 replies" aria-label="<?php echo htmlspecialchars($_v['data_row']['replies'], ENT_QUOTES);?>
 replies"><?php echo htmlspecialchars($_v['data_row']['replies'], ENT_QUOTES);?>
</span><?php }?>
			<?php if($_v['data_row']['context']){?>
<span class="faint thread-context" title="Context read across this thread"><?php echo htmlspecialchars($_v['data_row']['context'], ENT_QUOTES);?>
</span><?php }?>
			<?php if($_v['data_row']['heard']){?>
<i class="ic ic-play" role="img" aria-label="Recorded"></i><?php }?>
			<?php if($_v['data_row']['unread']){?>
<span class="badge unread"><?php echo htmlspecialchars($_v['data_row']['unread'], ENT_QUOTES);?>
</span><?php }?>
			<?php if($_v['data_row']['awaiting']){?>
<span class="badge signal" title="Claude waits for your answer">reply</span><?php }?>
			<?php if($_v['data_row']['state']){?>
<span class="badge note-state <?php echo htmlspecialchars($_v['data_row']['state'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['data_row']['state'], ENT_QUOTES);?>
</span><?php }?>
		</span>
	</a>
<?php if($_v['data_row']['can_end']){?>
	<button class="btn-icon thread-stop" type="button" data-stop="<?php echo htmlspecialchars($_v['data_row']['run'], ENT_QUOTES);?>
" title="Stop the run behind this thread" aria-label="Stop the run behind this thread"><i class="ic ic-stop" aria-hidden="true"></i></button>
<?php }?>	<span class="thread-who"><?php $_v['data_user'] = $_v['data_row']['person'];?>
<span class="user-ref"><?php if($_v['data_user']['href']){?>
<a class="user-link" href="<?php echo htmlspecialchars($_v['data_user']['href'], ENT_QUOTES);?>
"><?php $_v['data_avatar'] = $_v['data_user'];?>
<span class="avatar sm<?php if($_v['data_avatar']['role']){?>
 role-<?php echo htmlspecialchars($_v['data_avatar']['role'], ENT_QUOTES); }?>" title="<?php echo htmlspecialchars($_v['data_avatar']['name'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['data_avatar']['initials'], ENT_QUOTES);?>
</span> <span class="user-name"><?php echo htmlspecialchars($_v['data_user']['name'], ENT_QUOTES);?>
</span></a><?php }else{ $_v['data_avatar'] = $_v['data_user'];?>
<span class="avatar sm<?php if($_v['data_avatar']['role']){?>
 role-<?php echo htmlspecialchars($_v['data_avatar']['role'], ENT_QUOTES); }?>" title="<?php echo htmlspecialchars($_v['data_avatar']['name'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['data_avatar']['initials'], ENT_QUOTES);?>
</span> <span class="user-name"><?php echo htmlspecialchars($_v['data_user']['name'], ENT_QUOTES);?>
</span><?php }?></span>
</span>
</li>

<?php }?>		</ol>
<?php }?>

		<h3 class="section-title">Threads</h3>
		<ol class="timeline" data-notes>
<?php if(!empty($_v['data']['rows']))foreach($_v['data']['rows'] as $_v['row']){?>			<?php $_v['data_row'] = $_v['row'];?>
<li class="<?php echo htmlspecialchars($_v['data_row']['className'], ENT_QUOTES);?>
">
	<a class="thread-open" href="<?php echo htmlspecialchars($_v['data_row']['href'], ENT_QUOTES);?>
" data-thread-id="<?php echo htmlspecialchars($_v['data_row']['id'], ENT_QUOTES);?>
"<?php if($_v['data_row']['selected']){?>
 aria-current="true"<?php }?>>
		<span class="thread-said"><?php echo htmlspecialchars($_v['data_row']['said'], ENT_QUOTES);?>
</span>
		<span class="thread-meta">
			<i class="ic ic-<?php if($_v['data_row']['kind'] == 'voice'){?>
mic<?php }elseif($_v['data_row']['kind'] == 'prompt'){?>
prompt<?php }else{?>
note<?php }?> thread-kind" role="img" aria-label="<?php echo htmlspecialchars($_v['data_row']['kind'], ENT_QUOTES);?>
"></i>
			<span class="faint" title="<?php echo htmlspecialchars($_v['data_row']['stamp'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['data_row']['ago'], ENT_QUOTES);?>
</span>
			<?php if($_v['data_row']['place']){?>
<span class="faint mono thread-place"><?php echo htmlspecialchars($_v['data_row']['place'], ENT_QUOTES);?>
</span><?php }?>
			<?php if($_v['data_row']['replies'] > 0){?>
<span class="faint thread-count" title="<?php echo htmlspecialchars($_v['data_row']['replies'], ENT_QUOTES);?>
 replies" aria-label="<?php echo htmlspecialchars($_v['data_row']['replies'], ENT_QUOTES);?>
 replies"><?php echo htmlspecialchars($_v['data_row']['replies'], ENT_QUOTES);?>
</span><?php }?>
			<?php if($_v['data_row']['context']){?>
<span class="faint thread-context" title="Context read across this thread"><?php echo htmlspecialchars($_v['data_row']['context'], ENT_QUOTES);?>
</span><?php }?>
			<?php if($_v['data_row']['heard']){?>
<i class="ic ic-play" role="img" aria-label="Recorded"></i><?php }?>
			<?php if($_v['data_row']['unread']){?>
<span class="badge unread"><?php echo htmlspecialchars($_v['data_row']['unread'], ENT_QUOTES);?>
</span><?php }?>
			<?php if($_v['data_row']['awaiting']){?>
<span class="badge signal" title="Claude waits for your answer">reply</span><?php }?>
			<?php if($_v['data_row']['state']){?>
<span class="badge note-state <?php echo htmlspecialchars($_v['data_row']['state'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['data_row']['state'], ENT_QUOTES);?>
</span><?php }?>
		</span>
	</a>
<?php if($_v['data_row']['can_end']){?>
	<button class="btn-icon thread-stop" type="button" data-stop="<?php echo htmlspecialchars($_v['data_row']['run'], ENT_QUOTES);?>
" title="Stop the run behind this thread" aria-label="Stop the run behind this thread"><i class="ic ic-stop" aria-hidden="true"></i></button>
<?php }?>	<span class="thread-who"><?php $_v['data_user'] = $_v['data_row']['person'];?>
<span class="user-ref"><?php if($_v['data_user']['href']){?>
<a class="user-link" href="<?php echo htmlspecialchars($_v['data_user']['href'], ENT_QUOTES);?>
"><?php $_v['data_avatar'] = $_v['data_user'];?>
<span class="avatar sm<?php if($_v['data_avatar']['role']){?>
 role-<?php echo htmlspecialchars($_v['data_avatar']['role'], ENT_QUOTES); }?>" title="<?php echo htmlspecialchars($_v['data_avatar']['name'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['data_avatar']['initials'], ENT_QUOTES);?>
</span> <span class="user-name"><?php echo htmlspecialchars($_v['data_user']['name'], ENT_QUOTES);?>
</span></a><?php }else{ $_v['data_avatar'] = $_v['data_user'];?>
<span class="avatar sm<?php if($_v['data_avatar']['role']){?>
 role-<?php echo htmlspecialchars($_v['data_avatar']['role'], ENT_QUOTES); }?>" title="<?php echo htmlspecialchars($_v['data_avatar']['name'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['data_avatar']['initials'], ENT_QUOTES);?>
</span> <span class="user-name"><?php echo htmlspecialchars($_v['data_user']['name'], ENT_QUOTES);?>
</span><?php }?></span>
</span>
</li>

<?php }else{?>
			<?php $_v['data_empty'] = $_v['data']['empty']; if($_v['data_empty']['tag'] == 'li'){?>
<li class="empty-state" role="status"><?php echo htmlspecialchars($_v['data_empty']['text'], ENT_QUOTES);?>
</li><?php }else{?>
<p class="empty-state" role="status"><?php echo htmlspecialchars($_v['data_empty']['text'], ENT_QUOTES); if($_v['data_empty']['href']){?>
 <a href="<?php echo htmlspecialchars($_v['data_empty']['href'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['data_empty']['label'], ENT_QUOTES);?>
</a><?php }?></p><?php }}?>		</ol>
	</aside>

	<section class="chat-pane" data-thread-pane>
		<div class="conversation">
			<div class="chat-blank">
				<a class="conversation-back" href="<?php echo htmlspecialchars($_v['data']['href'], ENT_QUOTES);?>
"><i class="ic ic-back" aria-hidden="true"></i> All threads</a>
				<h2>What should we work on?</h2>
				<p>Ask Claude in a folder, or start a thread for the people here. Every prompt and message stays here.</p>
				<?php $_v['data_composer'] = $_v['data']['composer'];?>
<form class="composer" data-send="<?php echo htmlspecialchars($_v['data_composer']['mode'], ENT_QUOTES);?>
"<?php if($_v['data_composer']['url']){?>
 data-send-url="<?php echo htmlspecialchars($_v['data_composer']['url'], ENT_QUOTES);?>
"<?php }?><?php if($_v['data_composer']['next']){?>
 data-next="<?php echo htmlspecialchars($_v['data_composer']['next'], ENT_QUOTES);?>
"<?php }?><?php if($_v['data_composer']['pane']){?>
 data-pane<?php }?>>
<?php if($_v['data_composer']['parent']){?>
	<input type="hidden" name="parent" value="<?php echo htmlspecialchars($_v['data_composer']['parent'], ENT_QUOTES);?>
">
<?php }?><?php if($_v['data_composer']['channel']){?>
	<input type="hidden" name="channel" value="<?php echo htmlspecialchars($_v['data_composer']['channel'], ENT_QUOTES);?>
">
<?php }?><?php if($_v['data_composer']['folder']){?>
	<input type="hidden" name="folder" value="<?php echo htmlspecialchars($_v['data_composer']['folder'], ENT_QUOTES);?>
">
<?php }?><?php if($_v['data_composer']['dir']){?>
	<input type="hidden" name="dir" value="<?php echo htmlspecialchars($_v['data_composer']['dir'], ENT_QUOTES);?>
">
<?php }?><?php if($_v['data_composer']['run']){?>
	<input type="hidden" name="run" value="<?php echo htmlspecialchars($_v['data_composer']['run'], ENT_QUOTES);?>
">
<?php }?><?php if($_v['data_composer']['area']){?>
	<input type="hidden" name="area" value="<?php echo htmlspecialchars($_v['data_composer']['area'], ENT_QUOTES);?>
">
<?php }?><?php if($_v['data_composer']['origin']){?>
	<input type="hidden" name="origin" value="<?php echo htmlspecialchars($_v['data_composer']['origin'], ENT_QUOTES);?>
">
<?php }?>	<div class="composer-box">
		<?php $_v['data_markdown'] = $_v['data_composer']['editor'];?>
<textarea name="<?php echo htmlspecialchars($_v['data_markdown']['name'], ENT_QUOTES);?>
" rows="<?php echo htmlspecialchars($_v['data_markdown']['rows'], ENT_QUOTES);?>
" spellcheck="false" data-markdown data-toolbar="<?php echo htmlspecialchars($_v['data_markdown']['toolbar'], ENT_QUOTES);?>
"<?php if($_v['data_markdown']['mentions']){?>
 data-mentions<?php }?><?php if($_v['data_markdown']['placeholder']){?>
 placeholder="<?php echo htmlspecialchars($_v['data_markdown']['placeholder'], ENT_QUOTES);?>
"<?php }?> aria-label="<?php echo htmlspecialchars($_v['data_markdown']['label'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['data_markdown']['value'], ENT_QUOTES);?>
</textarea>
		<div class="composer-foot">
<?php if($_v['data_composer']['agents']){?>
			<label class="composer-field" data-composer-agent>Agent
				<select name="agent" aria-label="Answers as"><?php if(!empty($_v['data_composer']['agents']))foreach($_v['data_composer']['agents'] as $_v['name']){?><option value="<?php echo htmlspecialchars($_v['name'], ENT_QUOTES);?>
"<?php if($_v['name'] == $_v['data_composer']['agent']){?>
 selected<?php }?>><?php echo htmlspecialchars($_v['name'], ENT_QUOTES);?>
</option><?php }?></select>
			</label>
<?php }?><?php if($_v['data_composer']['show_place']){?>
			<label class="composer-field" data-composer-place>In
				<input type="text" name="place" value="<?php echo htmlspecialchars($_v['data_composer']['place'], ENT_QUOTES);?>
" placeholder="folder/dir, empty is the root" spellcheck="false" autocomplete="off"<?php if($_v['data_composer']['places']){?>
 list="composer-places"<?php }?>>
<?php if($_v['data_composer']['places']){?>
				<datalist id="composer-places"><?php if(!empty($_v['data_composer']['places']))foreach($_v['data_composer']['places'] as $_v['place']){?><option value="<?php echo htmlspecialchars($_v['place'], ENT_QUOTES);?>
"><?php }?></datalist>
<?php }?>			</label>
<?php }?>			<span class="composer-space"></span>
<?php if($_v['data_composer']['mic']){?>
			<button class="btn btn-icon" type="button" data-voice-draft<?php if($_v['data_composer']['parent']){?>
 data-parent="<?php echo htmlspecialchars($_v['data_composer']['parent'], ENT_QUOTES);?>
" data-channel="<?php echo htmlspecialchars($_v['data_composer']['channel'], ENT_QUOTES);?>
"<?php }?> title="Record a prompt and transcribe it" aria-label="Record a prompt and transcribe it"><i class="ic ic-mic" aria-hidden="true"></i></button>
<?php }?>			<button class="btn btn-primary" type="submit" title="Enter sends, Shift+Enter adds a line">Send</button>
		</div>
	</div>
</form>

			</div>
		</div>
	</section>
</div>
