# SQL学习

1. sql对于大小写不敏感，记得加分号
2. 关键字建议用大写表示
3. 顺带一提，这个玩意是按照一句一句运行的，而非一整个,但是又有优先级这一说。

5. 1. Select 提取数据

    2. Update 更新数据

    3. Delete 删除数据

    4. Insert into 插入新数据

    5. Create database 创建新数据库

    6. Alter database 修改数据库

    7. Create table 创建新表

    8. Alter  table 变更数据库表

    9. Drop table 删除表

    10. Create index 创建索引

    11. Drop index 删除索引

运用例子：太多了\[https://www\.runoob\.com/sql/sql\-syntax\.html\]

SELECT column\_name\(s\)

FROM table\_name

WHERE condition

ORDER BY column\_name \[ASC\|DESC\]

---

## 表查找



### select

用法

SELECT column1, column2, \.\.\.

FROM table\_name;

或者column可以换成\*表示所有

---



### Select distinct 去除重复

SELECT DISTINCT column1, column2, \.\.\.

FROM table\_name;

用于去掉重复值返回结果

---



### Where 选择

SELECT column1, column2, \.\.\.

FROM table\_name

WHERE condition;

Ps:文本值（如字符）用单引号，数值不用

---



### And or

SELECT \* FROM Websites

WHERE alexa \> 15

AND \(country='CN' OR country='USA'\);

---



### Order by 排序

SELECT column1, column2, \.\.\.

FROM table\_name

ORDER BY column1, column2, \.\.\. ASC\|DESC;

> ASC 升序 DESC降序，多列时按照先后顺序排，相同再排第二个
> 
> 



---



### INSERT INTO 插入数据

INSERT INTO table\_name \(column1,column2,column3,\.\.\.\)

VALUES \(value1,value2,value3,\.\.\.\);

不知有没有方法能直接将大量数据插入

---



### Update更新/修改

> 慎用！ 如果忘记写where那么所有数据都会变
> 
> 

UPDATE table\_name

SET column1 = value1, column2 = value2, \.\.\.

WHERE condition;

---



### Delete删除

DELETE **FROM** table\_name

WHERE condition;

> 若没有WHREE那么整个表都会被删除
> 
> 

---



### Select top返回前几

> SELECT column1, column2, \.\.\.
> 
> FROM table\_name
> 
> LIMIT number;
> 
> 

Number 是返回前几行的数据

---



### Like 模糊搜索

> SELECT column1, column2, \.\.\.
> 
> FROM table\_name
> 
> WHERE column\_name LIKE pattern;或者WHERE name NOT LIKE '%oo%';
> 
> 

`LIKE` 操作符是 SQL 中用于在 `WHERE` 子句中进行模糊查询的关键字，它允许我们根据模式匹配来选择数据，通常与 `%` 和 `_` 通配符一起使用 NOT表示排除含有字段

例如:

> SELECT ProductName, Category
> 
> FROM Products
> 
> WHERE ProductName LIKE '\_e%';
> 
> 

表示第二位为e的产品全部找出来

同时若再前面加%表示包含e的全部,只在前面加%表示找出以XX结尾的

---

### 通配符 % \_ \[\]

在 SQL 中，\[charlist\] 通配符用于指定一个字符列表，用于匹配该列表中的任何一个字符。

它通常与 LIKE 操作符一起使用，用于模式匹配，比如在 WHERE 子句中。

> SELECT \* FROM Websites
> 
> WHERE name REGEXP '^\[A\-H\]'; 名字从A\-H
> 
> SELECT \* FROM Websites
> 
> WHERE name REGEXP '^\[GFs\]';名字以GFs开头
> 
> 

---

### In

> SELECT column1, column2, \.\.\.
> 
> FROM table\_name
> 
> WHERE column IN \(value1, value2, \.\.\.\);
> 
> 

---

### 别名

> SELECT column\_name AS alias\_name
>
> FROM table\_name;
>
> ------
>
> 

列的别名

> SELECT column\_name\(s\)
> 
> FROM table\_name AS alias\_name;
> 
> 

表的别名

------

### 表连接

#### inner

> SELECT column_name(s)
> FROM table1
> INNER JOIN table2
> ON table1.column_name=table2.column_name;

选择两表中相同的部分，on后面表示链接的条件

#### left

> SELECT column_name(s)
> FROM table1
> LEFT JOIN table2
> ON table1.column_name=table2.column_name;

返回**左表中所有的记录** 若右表中无相关记录则为NULL

#### right

同理

#### FULL

> SELECT column_name(s)
> FROM table1
> FULL OUTER JOIN table2
> ON table1.column_name=table2.column_name;

 同理，但是返回并集



***

### union

> SELECT column1, column2, ...
> FROM table1
> UNION
> SELECT column1, column2, ...
> FROM table2;

这个是去掉重复记录的

若将`UNION`改为`UNION ALL`则保留重复

***

### INSERT INTO SELECT

> INSERT INTO table2
> SELECT * FROM table1;

将一个表的所有列插入到一个已经存在的表

> INSERT INTO table2
> (column_name(s))
> SELECT column_name(s)
> FROM table1;

指定列复制

***

## 约束

> - **NOT NULL** - 指示某列不能存储 NULL 值。
> - **UNIQUE** - 保证某列的每行必须有唯一的值。
> - **PRIMARY KEY** - NOT NULL 和 UNIQUE 的结合。确保某列（或两个列多个列的结合）有唯一标识，有助于更容易更快速地找到表中的一个特定的记录。
> - **FOREIGN KEY** - 保证一个表中的数据匹配另一个表中的值的参照完整性。
> - **CHECK** - 保证列中的值符合指定的条件。
> - **DEFAULT** - 规定没有给列赋值时的默认值。
> - **INDEX** - 用于快速访问数据库表中的数据。

放在创造列的时候`column_name1 data_type(size) constraint_name,`

#### unique

一项

> CREATE TABLE Persons (
>     P_Id INT NOT NULL,
>     LastName VARCHAR(255) NOT NULL,
>     FirstName VARCHAR(255),
>     Address VARCHAR(255),
>     City VARCHAR(255),
>     UNIQUE (P_Id)
> );

多项

> CREATE TABLE Persons (
>     P_Id INT NOT NULL,
>     LastName VARCHAR(255) NOT NULL,
>     FirstName VARCHAR(255),
>     Address VARCHAR(255),
>     City VARCHAR(255),
>     CONSTRAINT uc_PersonID UNIQUE (P_Id, LastName)
> );

增加

> ALTER TABLE Persons
> ADD CONSTRAINT uc_PersonID UNIQUE (P_Id, LastName);

移除

> ALTER TABLE Persons
> DROP INDEX uc_PersonID;

#### PRIMARY KEY

同unique

#### FOREING KEY

> CREATE TABLE Orders
> (
> O_Id int NOT NULL,
> OrderNo int NOT NULL,
> P_Id int,
> PRIMARY KEY (O_Id),
> FOREIGN KEY (P_Id) REFERENCES Persons(P_Id)
> )

#### CHECK

> CREATE TABLE Persons
> (
> P_Id int NOT NULL,
> LastName varchar(255) NOT NULL,
> FirstName varchar(255),
> Address varchar(255),
> City varchar(255),
> CHECK (P_Id>0)
> )

***

### 表的修改（ALTER TABLE）

**语法**

```
-- 加列（可指定位置）
ALTER TABLE 表名 ADD [COLUMN] 列名 数据类型 [FIRST | AFTER 某列];


-- 删列
ALTER TABLE 表名 DROP [COLUMN] 列名;


-- 改类型 / 属性（不改名）
ALTER TABLE 表名 MODIFY [COLUMN] 列名 新数据类型 [约束];


-- 改名 + 改类型
ALTER TABLE 表名 CHANGE [COLUMN] 旧列名 新列名 新数据类型 [约束];


-- 表改名
ALTER TABLE 表名 RENAME [TO | AS] 新表名;


-- 主键
ALTER TABLE 表名 ADD PRIMARY KEY (列);
ALTER TABLE 表名 DROP PRIMARY KEY;


-- 索引
ALTER TABLE 表名 ADD [UNIQUE] INDEX 索引名 (列);
ALTER TABLE 表名 DROP INDEX 索引名;


-- 外键
ALTER TABLE 表名 ADD CONSTRAINT 外键名 FOREIGN KEY (列) REFERENCES 父表(列);
ALTER TABLE 表名 DROP FOREIGN KEY 外键名;


-- 默认值
ALTER TABLE 表名 ALTER COLUMN 列名 SET DEFAULT 值;
ALTER TABLE 表名 ALTER COLUMN 列名 DROP DEFAULT;
```

**参数说明**

- MODIFY 只改类型和属性，CHANGE 才能改列名；CHANGE 必须把新类型再写一遍。

- AFTER 某列 控制新列插在谁后面，FIRST 插到最前。

- 改类型可能截断数据（如 VARCHAR(100) 改成 VARCHAR(10)），先备份。

- 大表 ALTER 会锁表或重建表，线上要评估影响（可用 ALGORITHM=INPLACE）。

- DROP PRIMARY KEY 前要先去掉 AUTO_INCREMENT 属性，否则报错。

**示例**

```
-- 加一列，放在 alexa 后面
ALTER TABLE Websites ADD COLUMN description VARCHAR(200) AFTER alexa;


-- 改类型
ALTER TABLE Websites MODIFY COLUMN url VARCHAR(200) NOT NULL;


-- 改列名 + 类型
ALTER TABLE Websites CHANGE COLUMN description intro VARCHAR(300);


-- 加索引、加唯一约束
ALTER TABLE Websites ADD INDEX idx_alexa (alexa);
ALTER TABLE Websites ADD UNIQUE KEY uk_url (url);


-- 加外键
ALTER TABLE access_log
    ADD CONSTRAINT fk_log_site FOREIGN KEY (site_id) REFERENCES Websites(id);


-- 删列、删索引
ALTER TABLE Websites DROP INDEX idx_alexa;
ALTER TABLE Websites DROP COLUMN intro;


-- 表改名
ALTER TABLE Websites RENAME TO Sites;
```



***

### 数值类型

```
-- 语法
列名 TINYINT | SMALLINT | MEDIUMINT | INT | BIGINT | DECIMAL(M,D) | FLOAT | DOUBLE
```

| 类型          | 占用     | 范围 / 说明                        | 典型用途             |
| ------------- | -------- | ---------------------------------- | -------------------- |
| TINYINT       | 1 字节   | -128 ~ 127；加 UNSIGNED 为 0 ~ 255 | 状态、等级、布尔值   |
| SMALLINT      | 2 字节   | -32768 ~ 32767                     | 小范围计数           |
| MEDIUMINT     | 3 字节   | ±838 万                            | 较少使用             |
| INT / INTEGER | 4 字节   | ±21 亿                             | 常规 id、数量        |
| BIGINT        | 8 字节   | ±9.2×10¹⁸                          | 大表主键、毫秒时间戳 |
| DECIMAL(M,D)  | 变长     | M 总位数（≤65），D 小数位（≤30）   | **金额**、精确小数   |
| FLOAT         | 4 字节   | 约 7 位有效数字，有误差            | 科学计算、坐标       |
| DOUBLE        | 8 字节   | 约 15 位有效数字                   | 科学计算             |
| BIT(M)        | 1~8 字节 | 位字段，M 默认 1                   | 权限位标记           |

**参数说明**

- UNSIGNED：只存非负数，正数范围翻倍，常用于 id、数量。

- DECIMAL(10,2)：总共 10 位数字，其中 2 位小数，即最大 99999999.99。

- INT(11) 里的 11 只是**显示宽度**，不限制范围；MySQL 8.0.17 起已废弃该写法。

- ZEROFILL 会补前导零（同时隐含 UNSIGNED），已不推荐。

**示例**

```
CREATE TABLE Products (
    id     INT UNSIGNED   NOT NULL AUTO_INCREMENT,
    name   VARCHAR(100)   NOT NULL,
    price  DECIMAL(10, 2) NOT NULL,   -- 金额
    stock  INT UNSIGNED   DEFAULT 0,
    status TINYINT(1)     DEFAULT 1,  -- 1 上架 0 下架
    PRIMARY KEY (id)
);
```

### 1.2 字符串与文本类型

```
-- 语法
列名 CHAR(n) | VARCHAR(n) | TINYTEXT | TEXT | MEDIUMTEXT | LONGTEXT
   | ENUM('值1','值2',...) | SET('值1','值2',...)
   | BINARY(n) | VARBINARY(n) | TINYBLOB | BLOB | MEDIUMBLOB | LONGBLOB
```

| 类型                                    | 长度                  | 说明                                           |
| --------------------------------------- | --------------------- | ---------------------------------------------- |
| CHAR(n)                                 | 0~255 字符            | 定长，不足补空格；适合身份证、手机号、国家代码 |
| VARCHAR(n)                              | 0~65535 字节          | 变长，最常用；n 为最大字符数，按实际内容占空间 |
| TINYTEXT                                | 255 字节              | 短文本                                         |
| TEXT                                    | 65535 字节（约 64KB） | 正文、简介                                     |
| MEDIUMTEXT                              | 16MB                  | 长文章                                         |
| LONGTEXT                                | 4GB                   | 超大文本                                       |
| ENUM('a','b')                           | 1~2 字节              | 只能取列表中的一个值，写入非法值会报错         |
| SET('a','b')                            | 1~8 字节              | 可多选，最多 64 个成员                         |
| BINARY(n) / VARBINARY(n)                | 定长 / 变长           | 二进制字节串                                   |
| TINYBLOB / BLOB / MEDIUMBLOB / LONGBLOB | 255B ~ 4GB            | 图片、文件、加密数据                           |

**参数说明**

- CHAR 定长：存 'CN' 也占满 n 个字符，但读取快；VARCHAR 变长，省空间。

- TEXT / BLOB 不能有默认值，排序和索引也受限（只能前缀索引）。

- ENUM 插入列表外的值会报错（严格模式下）；以后要加枚举值必须 ALTER TABLE，扩展性差，业务枚举更推荐 TINYINT + 字典表。
