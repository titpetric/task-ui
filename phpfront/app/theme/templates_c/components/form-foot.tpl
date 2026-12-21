<?php $_v=&$this->vars;?>
<div class="form-foot">
<?php if($_v['data_foot']['cancel']){ if($_v['data_foot']['dialog']){?>
		<button type="button" class="<?php if($_v['data_foot']['small']){?>
btn btn-sm<?php }else{?>
btn<?php }?>" data-dialog-close>Cancel</button>
<?php }else{?>
		<a class="<?php if($_v['data_foot']['small']){?>
btn btn-sm<?php }else{?>
btn<?php }?>" href="<?php echo htmlspecialchars($_v['data_foot']['cancel'], ENT_QUOTES);?>
">Cancel</a>
<?php }?><?php }?>		<button class="btn btn-primary<?php if($_v['data_foot']['small']){?>
 btn-sm<?php }?>" type="submit"><?php echo htmlspecialchars($_v['data_foot']['submit'], ENT_QUOTES);?>
</button>
</div>
