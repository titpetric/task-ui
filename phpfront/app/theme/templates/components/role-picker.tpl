<div class="field">
	<label for="{data_role.id}">{data_role.label}</label>
	<select id="{data_role.id}" name="{data_role.name}"{if $data_role.disabled} disabled{/if}>
{foreach $data_role.options as $option}		<option value="{option.value}"{if $option.selected} selected{/if}>{option.label}</option>
{/foreach}	</select>
{if $data_role.help}	<small class="faint">{data_role.help}</small>
{/if}</div>
