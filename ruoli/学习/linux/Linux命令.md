```shell
# 显示包含"error"的行及后面2行
grep -A 2 "error" log.txt

# 显示包含"struct"的行及前后各1行
grep -C 1 "struct" code.h

# 删除某个服务或者应用
sudo apt remove --purge 应用或者服务名
```