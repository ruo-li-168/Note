# ppt
### dpi 改变：
- Regedit > **HKEY_CURRENT_USER\Software\Microsoft\Office\16.0\PowerPoint\Options** > 新建 DWORD (32 位) > 名：ExportBitmapResolution  值 (十进制)：300
### 图片倾斜：
- ppt > 设置图片格式 > 3 d 旋转
### 图片对齐
- 图片格式：排版>对齐
### 辅助线
- 视图>网格和参考线
# word
## 其他
#### 图片变糊
- 选项->高级->图片质量->不压缩文件
#### 修订模式：审阅 > 修订
#### F4：重复上一步操作（可以处理图片）

### 公式：
#### word自带
- alt+=（latex输入[[语句，处理方法#latex公式语句]]），输入完后回车变为公式，点击线性转换回来
- 制表位：19.5 居中，39.5 右对齐
	- ![](assets/制表位.png)
#### axmath
- 解决行内插入行间距变化，取消段落网格对齐
- 设置格式->详细设置 ![](assets/axmath格式设置.png)
#### Mathtype 
- 公式对齐：一行的公式写成一个公式
- 安装mathtype后，无法粘贴，出现错误‘53’：文件未找到：
	1. 首先确定自己电脑的位数（这里默认大家的电脑都是 64 位）
	2. 右击MathType桌面图标，点击“打开文件所在位置”，然后找到MathPage.WLL ，复制一份进行后续操作。MathPage.WLL 路径为：...\\MathType\\MathPage\\64\\MathPage.wll
	3. 最后一步，最最最关键放MathPage.wll到该目录下：C:\\Program Files\\Microsoft Office\\root\\Office16，替换掉MathPage.wll即可。
- 大小->定义
	![](assets/Pasted_image_20231022181336.png)

### 文献引用
- 
	编号格式->定义新编号格式->应用到内容 ![](assets/Pasted_image_20231022181647.png)
	引用->交叉引用 ![](assets/Pasted_image_20231022181703.png)
	ctrl+a->更新域->自动更新 ![](assets/Pasted_image_20231022181745.png)
### 插入横线脚注
- 引用->插入脚注右下角三角->自定义标记选择空格->插入
- 使插入的线顶格：
	 视图->大纲->引用->脚注中的显示备注->点击脚注后面的下拉箭头，选择“脚注分隔符”，此时可以将下方出现的横线前面的空格删除，即可实现脚注顶格的效果


```text
cat ./config/openclaw.json << 'EOF'
{
  "gateway": {
    "mode": "local",
    "bind": "lan",
    "port": 18789,
    "controlUi": {
      "enabled": true,
      "allowInsecureAuth": true,
      "dangerouslyDisableDeviceAuth": true,
      "dangerouslyAllowHostHeaderOriginFallback": true
    },
    "auth": {
      "mode": "token",
      "token": "your-secure-token-here"
    }
  }
}
EOF
```