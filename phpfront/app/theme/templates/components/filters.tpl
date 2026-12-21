<form method="get" action="{data_filters.action}" class="{data_filters.class}"{if $data_filters.htmx} hx-get="{data_filters.action}" hx-target="#runs-view" hx-select="#runs-view" hx-swap="outerHTML" hx-push-url="true"{/if}>
{foreach $data_filters.fields as $field}{if $field.type === "search"}	<input class="{field.class}" type="search" name="{field.name}" value="{field.value}" placeholder="{field.placeholder}" aria-label="{field.aria}"{if $field.shortcut} aria-keyshortcuts="{field.shortcut}"{/if}{if $field.title} title="{field.title}"{/if} spellcheck="false" autocomplete="off">
{elseif $field.type === "select"}	<label{if $field.labelClass} class="{field.labelClass}"{/if}{if $field.id} for="{field.id}"{/if}>{field.label}
		<select{if $field.id} id="{field.id}"{/if} name="{field.name}">
{if $field.empty}			<option value="">{field.empty}</option>
{/if}{foreach $field.options as $option}			<option value="{option.value}"{if $option.selected} selected{/if}>{option.label}</option>
{/foreach}		</select>
	</label>
{else}	<label{if $field.labelClass} class="{field.labelClass}"{/if}{if $field.id} for="{field.id}"{/if}>{field.label} <input{if $field.id} id="{field.id}"{/if} type="text" name="{field.name}" value="{field.value}"{if $field.list} list="{field.list}"{/if}{if $field.placeholder} placeholder="{field.placeholder}"{/if} spellcheck="false" autocomplete="off"></label>
{/if}{/foreach}{if $data_filters.details}	<details class="{data_filters.moreClass}"{if $data_filters.open} open{/if}>
		<summary class="faint">{data_filters.detailsLabel}{if $data_filters.detailed} <span class="badge signal">on</span>{/if}</summary>
		<div class="{data_filters.fieldsClass}">
{foreach $data_filters.advanced as $field}{if $field.type === "select"}			<label{if $field.id} for="{field.id}"{/if}>{field.label}
				<select{if $field.id} id="{field.id}"{/if} name="{field.name}">
{if $field.empty}					<option value="">{field.empty}</option>
{/if}{foreach $field.options as $option}					<option value="{option.value}"{if $option.selected} selected{/if}>{option.label}</option>
{/foreach}				</select>
			</label>
{else}			<label>{field.label} <input type="text" name="{field.name}" value="{field.value}"{if $field.list} list="{field.list}"{/if} spellcheck="false" autocomplete="off"></label>
{/if}{/foreach}			<div class="{data_filters.actionsClass}">
				<button class="btn btn-sm" type="submit">{data_filters.submit}</button>
{if $data_filters.clear}				<a class="btn btn-sm" href="{data_filters.clear}">{data_filters.clearLabel}</a>
{/if}			</div>
		</div>
	</details>
{else}{foreach $data_filters.hidden as $hidden}	<input type="hidden" name="{hidden.name}" value="{hidden.value}">
{/foreach}	<button class="btn" type="submit">{data_filters.submit}</button>
{if $data_filters.clear}	<a class="btn" href="{data_filters.clear}">{data_filters.clearLabel}</a>
{/if}{/if}{foreach $data_filters.datalist as $list}	<datalist id="{list.id}">
{foreach $list.values as $value}		<option value="{value}"></option>
{/foreach}	</datalist>
{/foreach}</form>
