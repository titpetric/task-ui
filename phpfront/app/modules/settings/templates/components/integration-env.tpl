						<p class="faint integration-env-note">A set API key fills these settings; an empty value keeps its default.</p>
						<div class="table-wrap integration-env">
							<table class="table">
								<thead><tr><th>Setting</th><th>Value</th></tr></thead>
								<tbody>
{foreach $data_env as $row}								<tr>
									<td><b>{row.label}</b><div class="faint">{row.help}</div></td>
{if $row.source}									<td><span class="faint">the API key</span>
{elseif $row.empty}									<td><span class="faint">not sent</span>
{else}									<td>
									<input type="text" id="{row.id}" name="{row.name}" value="{row.value}" aria-label="{row.label}" autocomplete="off" spellcheck="false">
{/if}									</td>
								</tr>
{/foreach}								</tbody>
							</table>
						</div>
