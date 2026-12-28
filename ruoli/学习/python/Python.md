# 基本语法
## 直接执行；该文件时执行下方代码，被导入时不执行
```python
if __name__ == "__main__":
    app.run(debug=True)
```
## 打印
```python
print("Hello,World")
```

## 装饰器@
语法糖
## \_\_name\_\_
当前模块名称

## 列表推导式
```python
[{"id": g.id, "groupname": g.groupname} for g in akgroup]
```