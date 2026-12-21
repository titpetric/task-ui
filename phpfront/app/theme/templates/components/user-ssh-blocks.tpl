{foreach $data_user_ssh.blocks as $part}{if $part.id}<section class="block user-ssh" id="{part.id}">
{else}<section class="block user-ssh">
{/if}{eval $data_block = $part.block}{include components/block-head.tpl}
{eval $data_keys = $part.rows}{include components/key-table.tpl}
</section>
{/foreach}{if $data_user_ssh.dialogs}{eval $data_wsdialogs = $data_user_ssh.dialogs}{include components/ws-key-dialogs.tpl}{/if}
