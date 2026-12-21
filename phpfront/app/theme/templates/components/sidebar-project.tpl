				<div class="project{if $data_project.active} active{/if}{if $data_project.untracked} untracked{/if}{if $data_project.missing} missing{/if}" data-project="{data_project.id}"{if $data_project.hidden} hidden{/if}>
					<a class="section{if $data_project.here} active{/if}" href="{base}{data_project.href}" data-folder="{data_project.id}" title="{data_project.title}">
{eval $data_icon = $data_project}{include components/sidebar-icon.tpl}<span>{data_project.name}</span>
{if $data_project.bad}<small class="bad" title="{data_project.badTitle}">{data_project.badge}</small>{elseif $data_project.counted}<small>{data_project.count}</small>{/if}
					</a>
{if $data_project.missing && $data_project.canDelete}					<button type="button" class="btn-icon sidebar-hide" data-delete="{data_project.deleteApi}" data-confirm="{data_project.deleteConfirm}" data-confirm-ok="Remove" data-next="reload" data-notice="Removed from sidebar" title="Remove from sidebar" aria-label="Remove {data_project.name} from the sidebar"><i class="ic ic-trash" aria-hidden="true"></i></button>
{elseif $data_project.canHide}					<button type="button" class="btn-icon sidebar-hide" data-api="{data_project.hideApi}" data-method="PUT" data-body="{data_project.hideBody}" data-confirm="Remove {data_project.name} from the sidebar? The folder stays on disk." data-confirm-ok="Remove" data-next="reload" data-notice="Removed from sidebar" title="Remove from sidebar" aria-label="Remove {data_project.name} from the sidebar"><i class="ic ic-x" aria-hidden="true"></i></button>
{/if}				</div>
