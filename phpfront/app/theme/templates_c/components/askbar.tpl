<?php $_v=&$this->vars; if($_v['data']['workspace'] && $_v['data']['can']['workspace/view']){?>

		<form class="askbar" method="get" action="<?php echo htmlspecialchars($_v['data']['base'], ENT_QUOTES);?>
/w/<?php echo htmlspecialchars($_v['data']['workspace'], ENT_QUOTES);?>
/ask" role="search">
			<input id="askbar-q" class="askbar-input" type="search" name="q" placeholder="Ask this workspace" aria-label="Ask this workspace" aria-controls="askbar-results" autocomplete="off" hx-get="<?php echo htmlspecialchars($_v['data']['base'], ENT_QUOTES);?>
/w/<?php echo htmlspecialchars($_v['data']['workspace'], ENT_QUOTES);?>
/ask" hx-trigger="input changed delay:250ms, search" hx-target="#askbar-results" hx-swap="innerHTML" hx-sync="this:replace">
			<div id="askbar-results" class="askbar-results" aria-live="polite"></div>
		</form>
<?php }?>
