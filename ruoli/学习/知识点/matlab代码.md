### 一部分常用命令
#### eval: 保存多个图像  
- eval (sprintf ('saveas (m1,''F:\\定标\\新_质量屏和湍流屏都从 0 开始\\tu\\p%d.png'')', n));
#### linspace: 向量
- linspace (左边界, 有边界, 点数);
#### gampdf: 伽马分布
- gampdf (x1,x2);
#### cross: 叉乘
- cross (x 1, x 2);
#### gammainc: 不完全伽马函数
- gammainc (x 1, x 2,'upper');//默认为 lower
#### 求解等式和不等式
- syms x
	eqn=sin (x)\==1;
	solve (eqn, x)
#### 希腊字母
	[[语句，处理方法#希腊字母]]

#### 删除矩阵元素
- hen (\[11:1:19])=\[]
#### ones: 创建全为 1 的矩阵
- ones (m, n)
#### interp2: 插值
- interp2(x,y,z,xi,yi);
	x，y：原本数据的大小矩阵
	xi，yi：插值后的大小矩阵
	z：需要插值的数据
#### isequal: 判断矩阵相等
- isequal(a,b)
#### save: 保存矩阵到对应文件夹
- save('/path/to/folder/filename.mat', 'yourMatrix');
#### size: 矩阵大小
-  \ \[行,列]size(A)
### 图
#### 参数含义
- 'Interpreter','latex'：解释器latex/tex，默认tex
- 'FontName','Times New Roman'：字型
- 'FontSize',11：字体大小
- 'FontWeight','normal'：字体加粗normal/bold
- 'Position',\[0.15 0.13 0.7 0.8]：位置
	![](assets/Pasted_image_20231023110110.png)

#### 画动图
- ```
```c
	% for i=1: N1+1
	%     surf (x, y, Ef 1 (:,:, i).*conj (Ef 1 (:,:, i)),'EdgeColor','none'); view (0,90)
	%     set (gca, 'Fontname', 'Times New Roman', 'fontsize', 16);
	%     title ('靶面光强动态分布','fontname','华文仿宋','fontsize', 16)
	%     xlabel ('x/ m','fontname','times new roman','fontsize', 16)
	%     ylabel ('y/ m','fontname','times new roman','fontsize', 16)
	%     xlim ([-D/2 D/2]);
	%     ylim ([-D/2 D/2]);
	%     MakeGif ('my. Gif', i);
	%     %     pause (0.1);
	%     %     drawnow;
	% end
	% movie (fmat, 1,10)
```

#### 颜色及线型
- 颜色
	![](assets/Pasted_image_20230921143458.png)
	![](assets/Pasted_image_20230921144023.png) ![](assets/matlab画图点型.png)

#### 画多个曲线
- hold on;
- hold off: 解除hold on
#### cftool拟合式中有向量的公式
- 用三维拟合
- ![](assets/Pasted_image_20230925210921_2.png)
#### 保存图像
- 
	saveas (2,\[文件目录/文件名]);——保存图 2 的图像
	
	print(h,'F:\\hhy研究生文件\\OneDrive\\定标论文\\论文图片\\不同波长下的光束扩展速率 2.tif','-r600','-dtiff');——保存 600dpi tif图像
#### 轴
- xlabel('x')
- ylabel('y')
#### 设置轴的范围
- xlim\[xmin,xmax]
- semilogx(xx,yyl)
	 让坐标轴的间距变为0.1，1，10，100
#### 已经设置好的论文图代码
```cpp
figure(1);

ax=axes('Position',[0.15 0.15 0.67 0.80],'linewidth',2,'fontweight','bold','fontsize',12,'fontname','Times New Roman');

plot(x1,y1,'ro--','markersize',6,'MarkerFaceColor','r','LineWidth',1.2)
hold on
plot(x2,y2,'ks--','markersize',6,'MarkerFaceColor','k','LineWidth',1.2)
hold on
plot(x3,y3,'bd--','markersize',6,'MarkerFaceColor','b','LineWidth',1.2)

xlabel('\itL/km'); ylabel('\beta');

hh=legend('y1','y2','y3');
set(hh,'FontName','Times New Roman','FontSize',12,'FontWeight','normal','location','NorthWest')
% title('');
set(ax,'linewidth',2,'fontweight','bold','fontsize',12,'fontname','Times New Roman')
set(gca,'xtick',[1:1:10,])
```
#### 设置图例
- 
	hh=legend('x') ;
	
	'box','off'%边框
	
	'location','NorthWest'%位置


#### 文本框
- 
	hjj=annotation('textbox',\[0.20,0.2,0.1,0.1],'Interpreter','latex','String','\boldmath{$A_t=-0.001989\beta_0^2+0.02663\beta_0+0.1943$}')  
	set(hjj,'LineStyle','none')：无边框

