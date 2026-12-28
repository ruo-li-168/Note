## 命令
```c++

PS D:\learn\gitlearn> git config --global user.name "ruoli"//改名字
PS D:\learn\gitlearn> git config --global user.email 296796432@qq.com //改邮箱
PS D:\learn\gitlearn> git config --global credential.helper store//存密码
PS D:\learn\gitlearn> git config --global --list//查看global信息

git init//初始化仓库
git init my-repo//创建某个文件夹下的仓库，如果没有文件夹会创建

git status//查看仓库状态
git add file1//添加到暂存区
git add *.txt//把后缀txt的添加到暂存
git add .//把文件添加到暂存
git commit//提交
git log//查看提交的历史记录
git log --oneline//查看简洁记录
git log --merges//查看合并提交的哈希
```
![](assets/Pasted_image_20250701213025.png)
```cpp
git reset --soft 【版本号/历史版本号】//回溯到该版本号
gitt reset HEAD <file> //撤销暂存区
git relog//查看历史版本号

//查看差异
git diff//工作区vs暂存区
git diff HEAD //工作区+暂存区vs本地仓库
git diff --cached/--staged//暂存区vs本地仓库
git diff HEAD~，HEAD//上个版本和这个版本
git diff HEAD~2，HEAD//上两个版本和这个版本
git diff 【版本号】 【版本号】//比较两个版本之间后面加上文件名就只比较这个文件

//从暂存区中删除
git rm 【要删除的文件】
rm 【文件】+git add 【文件】
git rm --cached 【文件】//从暂存区删除，工作区保留
git rm -r*//删除文件夹下所有文件

//忽略文件（不能是已提交的文件）还可以忽略文件夹，空文件夹不会纳入git监控，但有文件就会（temp/）要加斜杠
建立/.gitignore文件，在里面写上需要忽略的文件
```
![](assets/Pasted_image_20250701225035.png)
```cpp
//在~/.ssh(没有就生成)生成SSH Key
ssh-keygen -t rsa -b 4096
私钥文件：id_rsa
公钥文件：id_rsa.pub
克隆仓库：git clone ssh-address
推送更新 git push <remote> <branch>
拉取更新 git pull<remote>

//如果使用了不是默认名字，添加config文件在文件中写入
#####################################
#By Jason
Host github.com
HostName github.com
PreferredAuthentications publickey
IdentityFile ~/.ssh/【自定义的名字】
#####################################	

//如果使用操作还是需要密码则要在ssh守护进程中加入你的ssh
ssh-agent bash//启动agent的bash
eval "$(ssh-agent -s)"//启动agent
ssh-add ~/.ssh/【自定义的名字】//加入你的ssh

//添加远程仓库
git clone

git remote add 远程仓库别名 远程仓库地址
git remote remove 远程仓库别名//移除
git branch -M 分支名 修改分支名称
git push -u 远程仓库名 分支名

//查看远程仓库
git remote -v

//拉取
git pull 远程仓库名 远程分支名：本地分支名


//分支
git branch//查看分支
git branch branch-name//创建分支
git checkout branch-name//切换分支
git switch branch-name//切换分支
git merge branch-name//合并分支
git merge --squash branch-name//压缩分支到暂存区，但是未提交
git branch -d branch -name//删除已合并分支
git branch -D branch -name//删除未合并分支
git checkout -b dev <commit-id> //恢复分支

//解决合并冲突
手工修改冲突文件，合并冲突内容
提交暂存区
提交修改（提交后自动完成合并）
//产生冲突后，想终止合并
git merge --abort
git log --oneline --graph --decorate --all//图形化查看分支

//rebase
git rebase branch-name//将两个分支合并为一条，合并谁，就会放到谁上面

//拉取但是不合并
git fetch 远程仓库 分支（要合并用merge）
```
git rebase会替换提交链，导致本地与远程仓库出现分歧，也就是那个链接的点不再是原来的哈希值
```cpp
git branch -vv//查看本地与远程分支的对应情况
git branch origin branch-name//将分支推送到远程
```
本地功能分支提交到远程提交
![](assets/Pasted_image_20250702222728.png)
```cpp
//储藏
git stash//保存未被提交的修改
git stash pop//恢复未被提交的修改
//可以理解为把修改保存为了一个文件，你可以在1分支上修改，发现其实不应该在1上修改时，你可以在2上pop
git stash list//查看暂时的文件
git stash drop stash索引号//删除对应的stash
git stash drop //删除最新的stash
git stash clear //删除所有stash

//标签管理
git tag v1.0//创建标签（当前HEAD位置）
git tag -a v1.0 -m "说明"//带注释的标签
git push origin v1.0//推送到远程，push没办法自动推送标签
git push origin --tags//推送本地所有标签

//子模块
git submodule add <url> <path>

git clone <repository_url>//克隆的仓库包含子模块
git submodule init
git submodule update
```
## git高级命令
```cpp
git rebase -i
修改提交历史
```
## git commit 规范
格式要求
类型（作用范围）：描述
![](assets/Pasted_image_20250702224832.png)

```cpp
//撤销
git revert commit-hash//相较于reset，不会删除历史记录，而是新建一个提交来反向修改
git revert HEAD//撤销最近一次的修改
git revert <oldest-commit-hash>..<latest-commit-hash>//撤销多个连续提交
git revert -m 1 <merge-commit-hash>//撤销合并提交，1表示保留第一个分支，丢弃第二个分支
//恢复更改
git restore .//恢复所有文件
git restore <file>//恢复指定文件
```

## 强制删除git中某个文件，历史中也是
```bash
git filter-branch --force --index-filter \
  "git rm --cached --ignore-unmatch go/2025-08-21/8/test_log_1755769008.log" \
  --prune-empty --tag-name-filter cat -- --all
```
## 常用，工作中经常遇到的
1. git rebase -i master: 从该分支的第一个提交开始准备变基
	1. pick 变r，变名字
	2. pick变s，压缩
2. git push origin --delete \[分支名]
	1. 删除远程提交