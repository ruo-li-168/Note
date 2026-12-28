# 
## 虚拟机设置共享文件夹
- ![](assets/设置共享文件夹_1.png)
## 安装插件
### 安装
- 安装原理图 
	![](assets/linux下载软件.jpg)
- 联网安装步骤：
	1. 联网
	2. 更新软件资源列表到本地：sudo  apt-get  update
	3. 安装：sudo  apt-get  install
	4. 卸载：sudo  apt-get  remove
- 安装包安装：deb包安装 
	 sudo  dpkg  -i  xxx. deb——安装
	 sudo  dpkg  -r  xxx. deb——卸载
- 源码安装：
	1. 解压缩源代码包 
	2. cd  dir
	3. ./configure：检测文件是否缺失，创建makefile检测编译环境
	4. make  执行编译源码，生成库和执行文件
	5. sudo  make  install——安装
	6. sudo  make  distclean——卸载
### 插件
- vim编辑器ubuntu自带的不完整
	 sudo apt-get install vim
- 树状图——tree
	 sudo apt-get install tree 
- rar压缩——unrar
	 sudo apt-get install unrar ^unrar
- 管理软件——aptitude
	 sudo apt-get install aptitude ^aptitude
- g++编译器——g++
	 sudo apt-get install g++ ^bianyiqi
- 管理代码ctags
	![](assets/Screenshot_20240413_105823.jpg)
## vim配置
### 通用
- 在文件~/. vimrc中加入命令 
	 显示行数——set nu
### c++代码提示
- [[代码自动补全设置]]
- 
```bash
wget -qO- https://raw.github.com/ma6174/vim/master/setup.sh | sh -x 
//没有wget的自己apt一下，有些人输入没反应可以这样
//新建一个sh脚本文件
vi vim.sh  
//然后把一下内容复制进去
#!/bin/bash
echo "安装将花费一定时间，请耐心等待直到安装完成^_^"
if which apt-get >/dev/null; then
	sudo apt-get install -y vim vim-gnome ctags xclip astyle python-setuptools python-dev git
elif which yum >/dev/null; then
	sudo yum install -y gcc vim git ctags xclip astyle python-setuptools python-devel	
fi
##Add HomeBrew support on  Mac OS
if which brew >/dev/null;then
    echo "You are using HomeBrew tool"
    brew install vim ctags git astyle
fi
sudo easy_install -ZU autopep8 
sudo ln -s /usr/bin/ctags /usr/local/bin/ctags
mv -f ~/vim ~/vim_old
cd ~/ && git clone https://github.com/ma6174/vim.git
mv -f ~/.vim ~/.vim_old
mv -f ~/vim ~/.vim
mv -f ~/.vimrc ~/.vimrc_old
mv -f ~/.vim/.vimrc ~/
git clone https://github.com/gmarik/vundle.git ~/.vim/bundle/vundle
echo "ma6174正在努力为您安装bundle程序" > ma6174
echo "安装完毕将自动退出" >> ma6174
echo "请耐心等待" >> ma6174
vim ma6174 -c "BundleInstall" -c "q" -c "q"
rm ma6174
echo "安装完成"
//最后执行
sh vim.sh

```
- 原文件：`c++代码自动提示.txt`
