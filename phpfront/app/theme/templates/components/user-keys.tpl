<section class="block user-ssh" id="keys">
{eval $data_block = $data_user_keys.block}{include components/block-head.tpl}
{eval $data_keys = $data_user_keys.keys}{include components/key-table.tpl}
</section>
