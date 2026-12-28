# 指令整理

## 一、列表

```
emulator -list-avds                  # 所有 AVD
adb devices -l                       # 已连接设备（含型号/序列号）
adb -s emulator-5554 emu avd name    # 某台设备对应哪个 AVD
adb -s emulator-5554 emu avd status  # 运行状态
```

## 二、启动

```
emulator -avd Pixel_Tablet                                   # 普通启动（会读 Quick Boot 快照）
emulator @Pixel_Tablet -no-snapshot-load                     # 冷启动（@ 写法等价，排错时用）
emulator -avd Pixel_Tablet -no-snapshot-load -no-boot-anim   # 冷启动 + 跳开机动画
emulator -avd Pixel_Tablet -port 5556 -no-snapshot-load      # 多开时指定端口

# 脱离终端在后台起（推荐，否则会占住终端）
Start-Process emulator -ArgumentList '-avd','Pixel_Tablet','-no-snapshot-load'

# 全 TCP 走 whistle（等于 Studio 里找不到的那个字段）
emulator -avd Pixel_Tablet -http-proxy http://127.0.0.1:8899
```

## 三、关闭

```
adb -s emulator-5554 emu kill        # 优雅关闭（推荐）
adb emu kill                         # 只有一台设备时可省 -s
adb -s emulator-5554 reboot          # 只重启 Android 系统，模拟器窗口不关
adb -s emulator-5554 shell reboot -p # guest 内关机
Stop-Process -Name qemu-system-x86_64  # 强杀，最后手段（下次启动会提示异常退出）
```

## 四、顺带（设备侧常用）

```
adb -s emulator-5554 shell <cmd>                       # 执行 shell
adb -s emulator-5554 push .\x.crt /sdcard/Download/    # 传文件
adb -s emulator-5554 install -r app-debug.apk          # 装 APK
adb -s emulator-5554 reverse tcp:8081 tcp:8081         # 反向往宿主机端口
adb -s emulator-5554 logcat -v time                    # 日志
```