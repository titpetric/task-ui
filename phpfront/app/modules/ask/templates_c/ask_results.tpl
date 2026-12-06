<?php $_v=&$this->vars; if($_v['data']['show']){ if($_v['data']['has']){?>

<ul class="askbar-hits"><?php if(!empty($_v['data']['hits']))foreach($_v['data']['hits'] as $_v['hit']){?>
	<li><a href="<?php echo htmlspecialchars($_v['data']['action'], ENT_QUOTES);?>
?q=<?php echo htmlspecialchars($_v['data']['query'], ENT_QUOTES);?>
"><span class="mono askbar-path"><?php echo htmlspecialchars($_v['hit']['path'], ENT_QUOTES);?>
:<?php echo htmlspecialchars($_v['hit']['line'], ENT_QUOTES);?>
</span><span class="askbar-snippet"><?php echo htmlspecialchars($_v['hit']['snippet'], ENT_QUOTES);?>
</span></a></li>
<?php }?></ul>
<a class="askbar-all" href="<?php echo htmlspecialchars($_v['data']['action'], ENT_QUOTES);?>
?q=<?php echo htmlspecialchars($_v['data']['query'], ENT_QUOTES);?>
">All results</a>
<?php }else{?>

<p class="askbar-none"><?php echo htmlspecialchars($_v['data']['none'], ENT_QUOTES);?>
</p>
<?php }?><?php }?>
