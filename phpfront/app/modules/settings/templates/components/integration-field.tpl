{if $data_field.kind === "secret"}							<div class="field wf-wide">
								<label for="{data_field.id}">{data_field.label}{if $data_field.badge} <span class="badge{if $data_field.tone} {data_field.tone}{/if}">{data_field.badge}</span>{/if}</label>
								<input type="password" id="{data_field.id}" name="{data_field.name}" placeholder="{data_field.placeholder}" autocomplete="new-password" spellcheck="false">
								<small class="faint">{data_field.help}</small>
							</div>
{else}							<div class="field">
								<label for="{data_field.id}">{data_field.label}</label>
{if $data_field.kind === "select"}								<select id="{data_field.id}" name="{data_field.name}">
{foreach $data_field.options as $option}									<option value="{option.value}"{if $option.selected} selected{/if}>{option.value}</option>
{/foreach}								</select>
{else}								<input type="text" id="{data_field.id}" name="{data_field.name}" value="{data_field.value}" placeholder="{data_field.placeholder}" autocomplete="off" spellcheck="false">
{/if}								<small class="faint">{data_field.help}</small>
							</div>
{/if}