<?php $_v=&$this->vars;?>
# <?php echo $_v['title'];?>


Generated from the module by `atkins docs`. DO NOT EDIT.

<?php echo $_v['description'];?>


## Pages

<?php if(!$_v['routes']){?>
This module draws no page. It owns a data model other modules read: a
schema and the statements over it, and no route.

<?php }else{?>
| Method | Path | Answered by |
|--------|------|-------------|
<?php if(!empty($_v['routes']))foreach($_v['routes'] as $_v['route']){?>| `<?php echo $_v['route']['method'];?>
` | `<?php echo $_v['route']['path'];?>
` | [`<?php echo $_v['route']['file'];?>
`](<?php echo $_v['route']['file'];?>
) |<?php echo $_v['nl']; } }?>## Operations

<?php if(!empty($_v['classes']))foreach($_v['classes'] as $_v['class']){?>### `<?php echo $_v['class']['name'];?>
`

<?php echo $_v['class']['doc'];?>


| Method | What it does |
|--------|--------------|
<?php if(!empty($_v['class']['methods']))foreach($_v['class']['methods'] as $_v['method']){?>| `<?php echo $_v['method']['signature'];?>
` | <?php echo $_v['method']['doc'];?>
 |<?php echo $_v['nl']; } }?><?php if(!$_v['classes']){?>
This module owns no classes of its own. It reads the instance's tables
through `code/Task`.

<?php }?>---

The operations are the classes of `storage/` and `code/`, which hold every
statement and every rule this module runs.
