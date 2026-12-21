<div class="form-foot">
{if $data_foot.cancel}{if $data_foot.dialog}		<button type="button" class="{if $data_foot.small}btn btn-sm{else}btn{/if}" data-dialog-close>Cancel</button>
{else}		<a class="{if $data_foot.small}btn btn-sm{else}btn{/if}" href="{data_foot.cancel}">Cancel</a>
{/if}{/if}		<button class="btn btn-primary{if $data_foot.small} btn-sm{/if}" type="submit">{data_foot.submit}</button>
</div>
