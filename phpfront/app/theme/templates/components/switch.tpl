	<div class="field">
		<label class="switch-row" for="{data_switch.id}">
			<span class="switch">
				<input type="checkbox" id="{data_switch.id}" name="{data_switch.name}" value="1" data-type="toggle"{if $data_switch.checked} checked{/if}{if $data_switch.disabled} disabled{/if}>
				<i aria-hidden="true"></i>
			</span>
			<span>{data_switch.label}</span>
		</label>
	</div>
