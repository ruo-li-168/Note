# 示例
```python
from flask import Flask

app=Flask(__name__)

@app.route("/")

def index():

    return "This is my ak_database"

if __name__=="__main__":

    app.run(debug=True)
```

## 指定端口
```python
app.run(debug=True, port=8080)
```
## 指定方法
```python
@app.route("/login",methods=["GET","POST"])
```