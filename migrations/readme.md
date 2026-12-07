# MySQL Schema

`mysql/schema.sql` 是面向全新空数据库的完整初始化脚本，包含 `products`、`orders` 和 `order_items` 的最终表结构。

执行前先创建数据库，再导入脚本：

```bash
mysql -u <user> -p <database> < migrations/mysql/schema.sql
```

该脚本不支持升级已有数据库，也不会删除或修改现有表。已有生产数据库应使用独立、受控的升级方案。
