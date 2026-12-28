# 2026-11-19【审计日志模板】客户端导航栏配置优化（本期PC/Mobile，不支持Pad，支持按用户/部门/用户组配置）

# 导航栏审计操作类型多语言（name / detail_template）

> 占位符统一用 Go 模板写法 `{{.xxx}}`；语言代码统一用下划线（`zh_CN`、`zh_HK`、`zh_TW`、`ar_SA`…）。  
> `general_terms` / `fields` 均为空数组；`it_IT` 为占位条目，暂无译文。

## 排序移动端导航栏配置

- 标题语料 key：`woa_admin_tab_bar_config_sort_app_settings`
- 详情语料 key：`woa_admin_tab_bar_config_script_sort_app_settings`

```json
{
  "zh_CN": {
    "name": "排序移动端导航栏配置",
    "detail_template": "改变了【{{.moved_config_name}}】的配置位置",
    "general_terms": [],
    "fields": []
  },
  "zh_HK": {
    "name": "排序移動裝置版導覽列設定",
    "detail_template": "變更了「{{.moved_config_name}}」的設定位置",
    "general_terms": [],
    "fields": []
  },
  "zh_TW": {
    "name": "排序行動端導覽列設定",
    "detail_template": "變更了【{{.moved_config_name}}】的設定位置",
    "general_terms": [],
    "fields": []
  },
  "ar_SA": {
    "name": "فرز تكوين شريط تنقل الهاتف المحمول",
    "detail_template": "تم تغيير موضع تكوين \"{{.moved_config_name}}\"",
    "general_terms": [],
    "fields": []
  },
  "de_DE": {
    "name": "Sortierung: Mobile-Navigationsleisten-Konfiguration",
    "detail_template": "Konfigurationsposition von \"{{.moved_config_name}}\" geändert",
    "general_terms": [],
    "fields": []
  },
  "en_US": {
    "name": "Sort Mobile Navigation Bar Configuration",
    "detail_template": "Changed the configuration position of [{{.moved_config_name}}]",
    "general_terms": [],
    "fields": []
  },
  "es_ES": {
    "name": "Ordenar la configuración de la barra de navegación móvil",
    "detail_template": "Se cambió la posición de la configuración de \"{{.moved_config_name}}\"",
    "general_terms": [],
    "fields": []
  },
  "es_MX": {
    "name": "Se reordenó la configuración de la barra de navegación móvil",
    "detail_template": "Se cambió la posición de configuración de \"{{.moved_config_name}}\"",
    "general_terms": [],
    "fields": []
  },
  "fr_CA": {
    "name": "Réorganisation de la configuration de la barre de navigation mobile",
    "detail_template": "Position de configuration modifiée pour « {{.moved_config_name}} »",
    "general_terms": [],
    "fields": []
  },
  "fr_FR": {
    "name": "Trier la configuration de la barre de navigation mobile",
    "detail_template": "Position de la configuration « {{.moved_config_name}} » modifiée",
    "general_terms": [],
    "fields": []
  },
  "id_ID": {
    "name": "Pengurutan Konfigurasi Bar Navigasi Mobile",
    "detail_template": "Mengubah posisi konfigurasi \"{{.moved_config_name}}\"",
    "general_terms": [],
    "fields": []
  },
  "ja_JP": {
    "name": "モバイル端末のナビゲーションバー設定を並べ替え",
    "detail_template": "【{{.moved_config_name}}】の設定位置を変更しました",
    "general_terms": [],
    "fields": []
  },
  "ko_KR": {
    "name": "모바일 내비게이션 바 구성 정렬",
    "detail_template": "【{{.moved_config_name}}】의 설정 위치를 변경했습니다",
    "general_terms": [],
    "fields": []
  },
  "ms_MY": {
    "name": "Susun semula konfigurasi bar navigasi mudah alih",
    "detail_template": "Menukar kedudukan konfigurasi \"{{.moved_config_name}}\"",
    "general_terms": [],
    "fields": []
  },
  "pl_PL": {
    "name": "Sortuj konfigurację paska nawigacji na urządzeniu mobilnym",
    "detail_template": "Zmieniono pozycję konfiguracji \"{{.moved_config_name}}\"",
    "general_terms": [],
    "fields": []
  },
  "pt_BR": {
    "name": "Reordenou a configuração da barra de navegação do mobile",
    "detail_template": "Alterou a posição da configuração \"{{.moved_config_name}}\"",
    "general_terms": [],
    "fields": []
  },
  "pt_PT": {
    "name": "Reordenar a configuração da barra de navegação móvel",
    "detail_template": "Alterada a posição da configuração \"{{.moved_config_name}}\"",
    "general_terms": [],
    "fields": []
  },
  "ru_RU": {
    "name": "Сортировать конфигурацию мобильной панели навигации",
    "detail_template": "Изменено положение конфигурации \"{{.moved_config_name}}\"",
    "general_terms": [],
    "fields": []
  },
  "th_TH": {
    "name": "จัดเรียงลำดับการตั้งค่าแถบการนำทางบนมือถือ",
    "detail_template": "เปลี่ยนตำแหน่งการกำหนดค่าของ \"{{.moved_config_name}}\"",
    "general_terms": [],
    "fields": []
  },
  "vi_VN": {
    "name": "Sắp xếp cấu hình thanh điều hướng trên di động",
    "detail_template": "Đã thay đổi vị trí cấu hình của \"{{.moved_config_name}}\"",
    "general_terms": [],
    "fields": []
  },
  "it_IT": {
    "name": "",
    "detail_template": "",
    "general_terms": [],
    "fields": []
  }
}
```

## 排序桌面端导航栏配置

- 标题语料 key：`woa_admin_tab_bar_config_sort_pc_settings`
- 详情语料 key：`woa_admin_tab_bar_config_script_sort_pc_settings`

```json
{
  "zh_CN": {
    "name": "排序桌面端导航栏配置",
    "detail_template": "改变了【{{.moved_config_name}}】的配置位置",
    "general_terms": [],
    "fields": []
  },
  "zh_HK": {
    "name": "排序電腦版導覽列設定",
    "detail_template": "變更了「{{.moved_config_name}}」的設定位置",
    "general_terms": [],
    "fields": []
  },
  "zh_TW": {
    "name": "排序桌面端導覽列設定",
    "detail_template": "變更了【{{.moved_config_name}}】的設定位置",
    "general_terms": [],
    "fields": []
  },
  "ar_SA": {
    "name": "فرز تكوين شريط تنقل سطح المكتب",
    "detail_template": "تم تغيير موضع تكوين \"{{.moved_config_name}}\"",
    "general_terms": [],
    "fields": []
  },
  "de_DE": {
    "name": "Sortierung: Desktop-Navigationsleisten-Konfiguration",
    "detail_template": "Konfigurationsposition von \"{{.moved_config_name}}\" geändert",
    "general_terms": [],
    "fields": []
  },
  "en_US": {
    "name": "Sort Desktop Navigation Bar Configuration",
    "detail_template": "Changed the configuration position of [{{.moved_config_name}}]",
    "general_terms": [],
    "fields": []
  },
  "es_ES": {
    "name": "Ordenar la configuración de la barra de navegación del escritorio",
    "detail_template": "Se cambió la posición de la configuración de \"{{.moved_config_name}}\"",
    "general_terms": [],
    "fields": []
  },
  "es_MX": {
    "name": "Se reordenó la configuración de la barra de navegación de escritorio",
    "detail_template": "Se cambió la posición de configuración de \"{{.moved_config_name}}\"",
    "general_terms": [],
    "fields": []
  },
  "fr_CA": {
    "name": "Réorganisation de la configuration de la barre de navigation du bureau",
    "detail_template": "Position de configuration modifiée pour « {{.moved_config_name}} »",
    "general_terms": [],
    "fields": []
  },
  "fr_FR": {
    "name": "Trier la configuration de la barre de navigation de bureau",
    "detail_template": "Position de la configuration « {{.moved_config_name}} » modifiée",
    "general_terms": [],
    "fields": []
  },
  "id_ID": {
    "name": "Pengurutan Konfigurasi Bar Navigasi Desktop",
    "detail_template": "Mengubah posisi konfigurasi \"{{.moved_config_name}}\"",
    "general_terms": [],
    "fields": []
  },
  "ja_JP": {
    "name": "PC端末のナビゲーションバー設定を並べ替え",
    "detail_template": "【{{.moved_config_name}}】の設定位置を変更しました",
    "general_terms": [],
    "fields": []
  },
  "ko_KR": {
    "name": "데스크톱 내비게이션 바 구성 정렬",
    "detail_template": "【{{.moved_config_name}}】의 설정 위치를 변경했습니다",
    "general_terms": [],
    "fields": []
  },
  "ms_MY": {
    "name": "Susun semula konfigurasi bar navigasi desktop",
    "detail_template": "Menukar kedudukan konfigurasi \"{{.moved_config_name}}\"",
    "general_terms": [],
    "fields": []
  },
  "pl_PL": {
    "name": "Sortuj konfigurację paska nawigacji na komputerze",
    "detail_template": "Zmieniono pozycję konfiguracji \"{{.moved_config_name}}\"",
    "general_terms": [],
    "fields": []
  },
  "pt_BR": {
    "name": "Reordenou a configuração da barra de navegação do desktop",
    "detail_template": "Alterou a posição da configuração \"{{.moved_config_name}}\"",
    "general_terms": [],
    "fields": []
  },
  "pt_PT": {
    "name": "Reordenar a configuração da barra de navegação do ambiente de trabalho",
    "detail_template": "Alterada a posição da configuração \"{{.moved_config_name}}\"",
    "general_terms": [],
    "fields": []
  },
  "ru_RU": {
    "name": "Сортировать конфигурацию панели навигации для ПК",
    "detail_template": "Изменено положение конфигурации \"{{.moved_config_name}}\"",
    "general_terms": [],
    "fields": []
  },
  "th_TH": {
    "name": "จัดเรียงลำดับการตั้งค่าแถบการนำทางบนเดสก์ท็อป",
    "detail_template": "เปลี่ยนตำแหน่งการกำหนดค่าของ \"{{.moved_config_name}}\"",
    "general_terms": [],
    "fields": []
  },
  "vi_VN": {
    "name": "Sắp xếp cấu hình thanh điều hướng trên máy tính",
    "detail_template": "Đã thay đổi vị trí cấu hình của \"{{.moved_config_name}}\"",
    "general_terms": [],
    "fields": []
  },
  "it_IT": {
    "name": "",
    "detail_template": "",
    "general_terms": [],
    "fields": []
  }
}
```

## 操作移动端导航栏配置

- 标题语料 key：`woa_admin_tab_bar_config_operate_app_settings`
- 详情语料 key：`woa_admin_tab_bar_config_script_operate_app_settings`

```json
{
  "zh_CN": {
    "name": "操作移动端导航栏配置",
    "detail_template": "{{.operate_type}}了【{{.config_name}}】的配置",
    "general_terms": [],
    "fields": []
  },
  "zh_HK": {
    "name": "操作移動裝置版導覽列設定",
    "detail_template": "{{.operate_type}}了「{{.config_name}}」的設定",
    "general_terms": [],
    "fields": []
  },
  "zh_TW": {
    "name": "操作行動端導覽列設定",
    "detail_template": "{{.operate_type}}了【{{.config_name}}】的設定",
    "general_terms": [],
    "fields": []
  },
  "ar_SA": {
    "name": "إدارة تكوين شريط تنقل الهاتف المحمول",
    "detail_template": "{{.operate_type}} تكوين \"{{.config_name}}\"",
    "general_terms": [],
    "fields": []
  },
  "de_DE": {
    "name": "Änderung: Mobile-Navigationsleisten-Konfiguration",
    "detail_template": "Konfiguration von \"{{.config_name}}\" {{.operate_type}}",
    "general_terms": [],
    "fields": []
  },
  "en_US": {
    "name": "Operate on Mobile Navigation Bar Configuration",
    "detail_template": "{{.operate_type}} the configuration of [{{.config_name}}]",
    "general_terms": [],
    "fields": []
  },
  "es_ES": {
    "name": "Gestionar la configuración de la barra de navegación móvil",
    "detail_template": "{{.operate_type}} la configuración de \"{{.config_name}}\"",
    "general_terms": [],
    "fields": []
  },
  "es_MX": {
    "name": "Se operó la configuración de la barra de navegación móvil",
    "detail_template": "{{.operate_type}} la configuración de \"{{.config_name}}\"",
    "general_terms": [],
    "fields": []
  },
  "fr_CA": {
    "name": "Opération sur la configuration de la barre de navigation mobile",
    "detail_template": "{{.operate_type}} la configuration de « {{.config_name}} »",
    "general_terms": [],
    "fields": []
  },
  "fr_FR": {
    "name": "Configurer la barre de navigation mobile",
    "detail_template": "{{.operate_type}} la configuration de « {{.config_name}} »",
    "general_terms": [],
    "fields": []
  },
  "id_ID": {
    "name": "Operasi pada Konfigurasi Bar Navigasi Mobile",
    "detail_template": "{{.operate_type}} konfigurasi \"{{.config_name}}\"",
    "general_terms": [],
    "fields": []
  },
  "ja_JP": {
    "name": "モバイル端末のナビゲーションバー設定を操作",
    "detail_template": "【{{.config_name}}】の設定を{{.operate_type}}しました",
    "general_terms": [],
    "fields": []
  },
  "ko_KR": {
    "name": "모바일 내비게이션 바 구성 조작",
    "detail_template": "【{{.config_name}}】의 설정을 {{.operate_type}}했습니다",
    "general_terms": [],
    "fields": []
  },
  "ms_MY": {
    "name": "Urus konfigurasi bar navigasi mudah alih",
    "detail_template": "{{.operate_type}} konfigurasi \"{{.config_name}}\"",
    "general_terms": [],
    "fields": []
  },
  "pl_PL": {
    "name": "Modyfikuj konfigurację paska nawigacji na urządzeniu mobilnym",
    "detail_template": "{{.operate_type}} – konfiguracja dla \"{{.config_name}}\"",
    "general_terms": [],
    "fields": []
  },
  "pt_BR": {
    "name": "Editou a configuração da barra de navegação do mobile",
    "detail_template": "{{.operate_type}} configuração para \"{{.config_name}}\"",
    "general_terms": [],
    "fields": []
  },
  "pt_PT": {
    "name": "Modificar a configuração da barra de navegação móvel",
    "detail_template": "{{.operate_type}} a configuração para \"{{.config_name}}\"",
    "general_terms": [],
    "fields": []
  },
  "ru_RU": {
    "name": "Управлять конфигурацией мобильной панели навигации",
    "detail_template": "{{.operate_type}} конфигурацию \"{{.config_name}}\"",
    "general_terms": [],
    "fields": []
  },
  "th_TH": {
    "name": "แก้ไขการตั้งค่าแถบการนำทางบนมือถือ",
    "detail_template": "{{.operate_type}}การกำหนดค่าของ \"{{.config_name}}\"",
    "general_terms": [],
    "fields": []
  },
  "vi_VN": {
    "name": "Quản lý cấu hình thanh điều hướng trên di động",
    "detail_template": "{{.operate_type}} cấu hình \"{{.config_name}}\"",
    "general_terms": [],
    "fields": []
  },
  "it_IT": {
    "name": "",
    "detail_template": "",
    "general_terms": [],
    "fields": []
  }
}
```

## 操作桌面端导航栏配置

- 标题语料 key：`woa_admin_tab_bar_config_operate_pc_settings`
- 详情语料 key：`woa_admin_tab_bar_config_script_operate_pc_settings`

```json
{
  "zh_CN": {
    "name": "操作桌面端导航栏配置",
    "detail_template": "{{.operate_type}}了【{{.config_name}}】的配置",
    "general_terms": [],
    "fields": []
  },
  "zh_HK": {
    "name": "操作電腦版導覽列設定",
    "detail_template": "{{.operate_type}}了「{{.config_name}}」的設定",
    "general_terms": [],
    "fields": []
  },
  "zh_TW": {
    "name": "操作桌面端導覽列設定",
    "detail_template": "{{.operate_type}}了【{{.config_name}}】的設定",
    "general_terms": [],
    "fields": []
  },
  "ar_SA": {
    "name": "إدارة تكوين شريط تنقل سطح المكتب",
    "detail_template": "{{.operate_type}} تكوين \"{{.config_name}}\"",
    "general_terms": [],
    "fields": []
  },
  "de_DE": {
    "name": "Änderung: Desktop-Navigationsleisten-Konfiguration",
    "detail_template": "Konfiguration von \"{{.config_name}}\" {{.operate_type}}",
    "general_terms": [],
    "fields": []
  },
  "en_US": {
    "name": "Operate on Desktop Navigation Bar Configuration",
    "detail_template": "{{.operate_type}} the configuration of [{{.config_name}}]",
    "general_terms": [],
    "fields": []
  },
  "es_ES": {
    "name": "Gestionar la configuración de la barra de navegación del escritorio",
    "detail_template": "{{.operate_type}} la configuración de \"{{.config_name}}\"",
    "general_terms": [],
    "fields": []
  },
  "es_MX": {
    "name": "Se operó la configuración de la barra de navegación de escritorio",
    "detail_template": "{{.operate_type}} la configuración de \"{{.config_name}}\"",
    "general_terms": [],
    "fields": []
  },
  "fr_CA": {
    "name": "Opération sur la configuration de la barre de navigation du bureau",
    "detail_template": "{{.operate_type}} la configuration de « {{.config_name}} »",
    "general_terms": [],
    "fields": []
  },
  "fr_FR": {
    "name": "Configurer la barre de navigation de bureau",
    "detail_template": "{{.operate_type}} la configuration de « {{.config_name}} »",
    "general_terms": [],
    "fields": []
  },
  "id_ID": {
    "name": "Operasi pada Konfigurasi Bar Navigasi Desktop",
    "detail_template": "{{.operate_type}} konfigurasi \"{{.config_name}}\"",
    "general_terms": [],
    "fields": []
  },
  "ja_JP": {
    "name": "PC端末のナビゲーションバー設定を操作",
    "detail_template": "【{{.config_name}}】の設定を{{.operate_type}}しました",
    "general_terms": [],
    "fields": []
  },
  "ko_KR": {
    "name": "데스크톱 내비게이션 바 구성 조작",
    "detail_template": "【{{.config_name}}】의 설정을 {{.operate_type}}했습니다",
    "general_terms": [],
    "fields": []
  },
  "ms_MY": {
    "name": "Urus konfigurasi bar navigasi desktop",
    "detail_template": "{{.operate_type}} konfigurasi \"{{.config_name}}\"",
    "general_terms": [],
    "fields": []
  },
  "pl_PL": {
    "name": "Modyfikuj konfigurację paska nawigacji na komputerze",
    "detail_template": "{{.operate_type}} – konfiguracja dla \"{{.config_name}}\"",
    "general_terms": [],
    "fields": []
  },
  "pt_BR": {
    "name": "Editou a configuração da barra de navegação do desktop",
    "detail_template": "{{.operate_type}} configuração para \"{{.config_name}}\"",
    "general_terms": [],
    "fields": []
  },
  "pt_PT": {
    "name": "Modificar a configuração da barra de navegação do ambiente de trabalho",
    "detail_template": "{{.operate_type}} a configuração para \"{{.config_name}}\"",
    "general_terms": [],
    "fields": []
  },
  "ru_RU": {
    "name": "Управлять конфигурацией панели навигации для ПК",
    "detail_template": "{{.operate_type}} конфигурацию \"{{.config_name}}\"",
    "general_terms": [],
    "fields": []
  },
  "th_TH": {
    "name": "แก้ไขการตั้งค่าแถบการนำทางบนเดสก์ท็อป",
    "detail_template": "{{.operate_type}}การกำหนดค่าของ \"{{.config_name}}\"",
    "general_terms": [],
    "fields": []
  },
  "vi_VN": {
    "name": "Quản lý cấu hình thanh điều hướng trên máy tính",
    "detail_template": "{{.operate_type}} cấu hình \"{{.config_name}}\"",
    "general_terms": [],
    "fields": []
  },
  "it_IT": {
    "name": "",
    "detail_template": "",
    "general_terms": [],
    "fields": []
  }
}
```

## 编辑桌面端导航栏配置

- 标题语料 key：`woa_admin_tab_bar_config_edit_pc_settings`
- 详情语料 key：`woa_admin_tab_bar_config_script_edit_pc_settings`

```json
{
  "zh_CN": {
    "name": "编辑桌面端导航栏配置",
    "detail_template": "更新配置：策略名称【{{.config_name}}】，可见范围【{{.visible_scope}}】，门户【{{.main_frame}}】，左侧栏外置入口【{{.primary}}】，左侧栏更多菜单入口【{{.more}}】，我的头像菜单入口【{{.personal_center_menu}}】",
    "general_terms": [],
    "fields": []
  },
  "zh_HK": {
    "name": "編輯桌面版導覽列配置",
    "detail_template": "更新設定：策略名稱【{{.config_name}}】，可見範圍【{{.visible_scope}}】，門戶【{{.main_frame}}】，左側欄外置入口【{{.primary}}】，左側欄更多功能表入口【{{.more}}】，我的頭像功能表入口【{{.personal_center_menu}}】",
    "general_terms": [],
    "fields": []
  },
  "zh_TW": {
    "name": "編輯桌面版導覽列設定",
    "detail_template": "更新設定：策略名稱【{{.config_name}}】，可見範圍【{{.visible_scope}}】，入口網站【{{.main_frame}}】，左側列外置入口【{{.primary}}】，左側列更多功能表入口【{{.more}}】，我的頭像功能表入口【{{.personal_center_menu}}】",
    "general_terms": [],
    "fields": []
  },
  "ar_SA": {
    "name": "تحرير تكوين شريط التنقل لسطح المكتب",
    "detail_template": "تم تحديث التكوين: اسم السياسة [{{.config_name}}]، نطاق الرؤية [{{.visible_scope}}]، البوابة [{{.main_frame}}]، المدخل الخارجي للشريط الجانبي الأيمن [{{.primary}}]، مدخل قائمة \"المزيد\" للشريط الجانبي الأيمن [{{.more}}]، مدخل قائمة صورتي الشخصية [{{.personal_center_menu}}]",
    "general_terms": [],
    "fields": []
  },
  "de_DE": {
    "name": "Konfiguration der Desktop-Navigationsleiste bearbeiten",
    "detail_template": "Aktualisierte Konfiguration: Richtlinienname [{{.config_name}}], Sichtbarkeitsbereich [{{.visible_scope}}], Portal [{{.main_frame}}], externer Einstieg in der linken Seitenleiste [{{.primary}}], Menüeintrag „Mehr“ in der linken Seitenleiste [{{.more}}], Menüeintrag für eigenes Profilbild [{{.personal_center_menu}}]",
    "general_terms": [],
    "fields": []
  },
  "en_US": {
    "name": "Edit desktop navigation bar configuration",
    "detail_template": "Update configuration: Policy name [{{.config_name}}], visibility scope [{{.visible_scope}}], portal [{{.main_frame}}], left sidebar external entry [{{.primary}}], left sidebar More menu entry [{{.more}}], profile picture menu entry [{{.personal_center_menu}}]",
    "general_terms": [],
    "fields": []
  },
  "es_ES": {
    "name": "Editar configuración de la barra de navegación de escritorio",
    "detail_template": "Configuración actualizada: Nombre de directiva 【{{.config_name}}】, ámbito de visibilidad 【{{.visible_scope}}】, portal 【{{.main_frame}}】, entrada externa de la barra lateral izquierda 【{{.primary}}】, entrada del menú Más de la barra lateral izquierda 【{{.more}}】, entrada del menú de mi foto de perfil 【{{.personal_center_menu}}】",
    "general_terms": [],
    "fields": []
  },
  "es_MX": {
    "name": "Editar configuración de la barra de navegación de escritorio",
    "detail_template": "Configuración actualizada: Nombre de la directiva [{{.config_name}}], Ámbito visible [{{.visible_scope}}], Portal [{{.main_frame}}], Acceso externo de la barra lateral izquierda [{{.primary}}], Acceso a Más del menú de la barra lateral izquierda [{{.more}}], Acceso al menú de Foto de perfil [{{.personal_center_menu}}]",
    "general_terms": [],
    "fields": []
  },
  "fr_CA": {
    "name": "Modifier la configuration de la barre de navigation du bureau",
    "detail_template": "Configuration mise à jour : Nom de la politique [{{.config_name}}], Portée de visibilité [{{.visible_scope}}], Portail [{{.main_frame}}], Entrée externe de la barre latérale gauche [{{.primary}}], Entrée du menu Plus de la barre latérale gauche [{{.more}}], Entrée du menu de la photo de profil [{{.personal_center_menu}}]",
    "general_terms": [],
    "fields": []
  },
  "fr_FR": {
    "name": "Modifier la configuration de la barre de navigation du bureau.",
    "detail_template": "Configuration mise à jour : nom de la stratégie [{{.config_name}}], périmètre visible [{{.visible_scope}}], portail [{{.main_frame}}], entrée externe de la barre latérale gauche [{{.primary}}], entrée du menu Plus de la barre latérale gauche [{{.more}}], entrée du menu Photo de profil [{{.personal_center_menu}}]",
    "general_terms": [],
    "fields": []
  },
  "id_ID": {
    "name": "Edit konfigurasi bilah navigasi desktop",
    "detail_template": "Konfigurasi diperbarui: Nama kebijakan [{{.config_name}}], cakupan terlihat [{{.visible_scope}}], portal [{{.main_frame}}], entri eksternal bilah sisi kiri [{{.primary}}], entri menu Lainnya bilah sisi kiri [{{.more}}], entri menu foto profil saya [{{.personal_center_menu}}]",
    "general_terms": [],
    "fields": []
  },
  "ja_JP": {
    "name": "デスクトップナビゲーションバー設定を編集",
    "detail_template": "設定を更新：ポリシー名【{{.config_name}}】、表示範囲【{{.visible_scope}}】、ポータル【{{.main_frame}}】、左サイドバーの外部エントリ【{{.primary}}】、左サイドバーの「その他」メニューのエントリ【{{.more}}】、マイアイコンメニューのエントリ【{{.personal_center_menu}}】",
    "general_terms": [],
    "fields": []
  },
  "ko_KR": {
    "name": "데스크톱 탐색 모음 구성 편집",
    "detail_template": "구성 업데이트: 정책 이름 [{{.config_name}}], 표시 범위 [{{.visible_scope}}], 포털 [{{.main_frame}}], 왼쪽 사이드바 외부 바로가기 [{{.primary}}], 왼쪽 사이드바 더보기 메뉴 바로가기 [{{.more}}], 내 프로필 메뉴 바로가기 [{{.personal_center_menu}}]",
    "general_terms": [],
    "fields": []
  },
  "ms_MY": {
    "name": "Sunting konfigurasi bar navigasi desktop",
    "detail_template": "Konfigurasi dikemas kini: Nama dasar [{{.config_name}}], skop keterlihatan [{{.visible_scope}}], portal [{{.main_frame}}], entri luaran bar sisi kiri [{{.primary}}], entri menu Lagi pada bar sisi kiri [{{.more}}], entri menu gambar profil [{{.personal_center_menu}}]",
    "general_terms": [],
    "fields": []
  },
  "pl_PL": {
    "name": "Edytuj konfigurację desktopowego paska nawigacji",
    "detail_template": "Zaktualizowano konfigurację: Nazwa zasad [{{.config_name}}], zakres widoczności [{{.visible_scope}}], portal [{{.main_frame}}], zewnętrzna pozycja lewego paska bocznego [{{.primary}}], pozycja menu Więcej lewego paska bocznego [{{.more}}], pozycja menu zdjęcia profilowego [{{.personal_center_menu}}]",
    "general_terms": [],
    "fields": []
  },
  "pt_BR": {
    "name": "Editar configuração da barra de navegação da área de trabalho",
    "detail_template": "Configuração atualizada: Nome da política [{{.config_name}}], Escopo visível [{{.visible_scope}}], Portal [{{.main_frame}}], Entrada externa da barra lateral esquerda [{{.primary}}], Entrada do menu \"Mais\" da barra lateral esquerda [{{.more}}], Entrada do menu da foto de perfil [{{.personal_center_menu}}]",
    "general_terms": [],
    "fields": []
  },
  "pt_PT": {
    "name": "Editar configuração da barra de navegação do ambiente de trabalho",
    "detail_template": "Configuração atualizada: Nome da política [{{.config_name}}], âmbito visível [{{.visible_scope}}], portal [{{.main_frame}}], entrada externa da barra lateral esquerda [{{.primary}}], entrada do menu Mais da barra lateral esquerda [{{.more}}], entrada do menu da fotografia de perfil [{{.personal_center_menu}}]",
    "general_terms": [],
    "fields": []
  },
  "ru_RU": {
    "name": "Изменить настройку панели навигации рабочего стола",
    "detail_template": "Обновлена конфигурация: Название политики [{{.config_name}}], Область видимости [{{.visible_scope}}], Портал [{{.main_frame}}], Внешний пункт левой боковой панели [{{.primary}}], Пункт меню \"Еще\" левой боковой панели [{{.more}}], Пункт меню аватара профиля [{{.personal_center_menu}}]",
    "general_terms": [],
    "fields": []
  },
  "th_TH": {
    "name": "แก้ไขการกำหนดค่าแถบนำทางบนเดสก์ท็อป",
    "detail_template": "อัปเดตการกำหนดค่า: ชื่อนโยบาย [{{.config_name}}], ขอบเขตที่มองเห็นได้ [{{.visible_scope}}], พอร์ทัล [{{.main_frame}}], รายการภายนอกของแถบด้านข้างซ้าย [{{.primary}}], รายการเมนูเพิ่มเติมของแถบด้านข้างซ้าย [{{.more}}], รายการเมนูรูปโปรไฟล์ [{{.personal_center_menu}}]",
    "general_terms": [],
    "fields": []
  },
  "vi_VN": {
    "name": "Chỉnh sửa cấu hình thanh điều hướng máy tính",
    "detail_template": "Đã cập nhật cấu hình: Tên chính sách [{{.config_name}}], Phạm vi hiển thị [{{.visible_scope}}], Cổng thông tin [{{.main_frame}}], Mục nhập bên ngoài của thanh bên trái [{{.primary}}], Mục nhập menu Thêm của thanh bên trái [{{.more}}], Mục nhập menu ảnh hồ sơ [{{.personal_center_menu}}]",
    "general_terms": [],
    "fields": []
  },
  "it_IT": {
    "name": "",
    "detail_template": "",
    "general_terms": [],
    "fields": []
  }
}
```

## 编辑移动端导航栏配置

- 标题语料 key：`woa_admin_tab_bar_config_edit_app_settings`
- 详情语料 key：`woa_admin_tab_bar_config_script_edit_app_settings`

```json
{
  "zh_CN": {
    "name": "编辑移动端导航栏配置",
    "detail_template": "更新配置：策略名称【{{.config_name}}】，可见范围【{{.visible_scope}}】，导航栏外置入口【{{.primary}}】，捷径入口【{{.more}}】，我的页面菜单入口【{{.me_menu}}】",
    "general_terms": [],
    "fields": []
  },
  "zh_HK": {
    "name": "編輯流動裝置導覽列配置",
    "detail_template": "更新設定：策略名稱【{{.config_name}}】，可見範圍【{{.visible_scope}}】，導覽列外置入口【{{.primary}}】，捷徑入口【{{.more}}】，我的頁面選單入口【{{.me_menu}}】",
    "general_terms": [],
    "fields": []
  },
  "zh_TW": {
    "name": "編輯行動裝置導覽列設定",
    "detail_template": "更新設定: 策略名稱【{{.config_name}}】，可見範圍【{{.visible_scope}}】，導覽列外置入口【{{.primary}}】，捷徑入口【{{.more}}】，我的頁面選單入口【{{.me_menu}}】",
    "general_terms": [],
    "fields": []
  },
  "ar_SA": {
    "name": "تحرير تكوين شريط التنقل للجوال",
    "detail_template": "تحديث الإعدادات: اسم السياسة [{{.config_name}}]، نطاق الرؤية [{{.visible_scope}}]، مدخل خارجي لشريط التنقل [{{.primary}}]، مدخل مفتاح الاختصار [{{.more}}]، مدخل قائمة صفحة \"أنا\" [{{.me_menu}}]",
    "general_terms": [],
    "fields": []
  },
  "de_DE": {
    "name": "Konfiguration der mobilen Navigationsleiste bearbeiten",
    "detail_template": "Konfiguration aktualisieren: Richtlinienname [{{.config_name}}], Sichtbarkeitsbereich [{{.visible_scope}}], externer Navigationsleisteneintrag [{{.primary}}], Schnellzugriffseintrag [{{.more}}], Menüeintrag der Seite „Ich“ [{{.me_menu}}]",
    "general_terms": [],
    "fields": []
  },
  "en_US": {
    "name": "Edit mobile navigation bar configuration",
    "detail_template": "Updated configuration: Policy Name [{{.config_name}}], Visibility Scope [{{.visible_scope}}], Navigation Bar External Entry [{{.primary}}], Shortcut Entry [{{.more}}], \"Me\" Page Menu Entry [{{.me_menu}}]",
    "general_terms": [],
    "fields": []
  },
  "es_ES": {
    "name": "Editar configuración de la barra de navegación móvil",
    "detail_template": "Configuración actualizada: Nombre de la política [{{.config_name}}], Ámbito de visibilidad [{{.visible_scope}}], Entrada externa de la barra de navegación [{{.primary}}], Entrada de acceso directo [{{.more}}], Entrada del menú de la página \"Yo\" [{{.me_menu}}]",
    "general_terms": [],
    "fields": []
  },
  "es_MX": {
    "name": "Editar configuración de la barra de navegación móvil",
    "detail_template": "Configuración actualizada: Nombre de la política [{{.config_name}}], Ámbito de visibilidad [{{.visible_scope}}], Entradas externas de la barra de navegación [{{.primary}}], Atajos de teclado [{{.more}}], Entradas del menú de la página \"Yo\" [{{.me_menu}}].",
    "general_terms": [],
    "fields": []
  },
  "fr_CA": {
    "name": "Modifier la configuration de la barre de navigation mobile",
    "detail_template": "Configuration mise à jour : Nom de la stratégie ({{.config_name}}), Portée de visibilité ({{.visible_scope}}), Entrée externe de la barre de navigation ({{.primary}}), Entrée de raccourci ({{.more}}), Entrée de menu de la page « Moi » ({{.me_menu}})",
    "general_terms": [],
    "fields": []
  },
  "fr_FR": {
    "name": "Modifier la configuration de la barre de navigation mobile.",
    "detail_template": "Configuration mise à jour : nom de la stratégie [{{.config_name}}], portée de visibilité [{{.visible_scope}}], entrée externe de la barre de navigation [{{.primary}}], entrée des raccourcis [{{.more}}], entrée du menu de la page « Moi » [{{.me_menu}}]",
    "general_terms": [],
    "fields": []
  },
  "id_ID": {
    "name": "Edit konfigurasi bilah navigasi seluler",
    "detail_template": "Konfigurasi diperbarui: Nama Kebijakan [{{.config_name}}], Cakupan Visibilitas [{{.visible_scope}}], Entri Eksternal Bilah Navigasi [{{.primary}}], Entri Pintasan [{{.more}}], Entri Menu Halaman \"Saya\" [{{.me_menu}}]",
    "general_terms": [],
    "fields": []
  },
  "ja_JP": {
    "name": "モバイルのナビゲーションバーの設定を編集する",
    "detail_template": "設定を更新：ポリシー名【{{.config_name}}】、表示範囲【{{.visible_scope}}】、ナビゲーションバーの外部エントリ【{{.primary}}】、ショートカットエントリ【{{.more}}】、マイページメニューのエントリ【{{.me_menu}}】",
    "general_terms": [],
    "fields": []
  },
  "ko_KR": {
    "name": "모바일 탐색 모음 구성 편집",
    "detail_template": "설정 업데이트: 정책명【{{.config_name}}】, 표시 범위【{{.visible_scope}}】, 내비게이션 바 외부 항목【{{.primary}}】, 바로 가기 항목【{{.more}}】, 마이 페이지 메뉴 항목【{{.me_menu}}】",
    "general_terms": [],
    "fields": []
  },
  "ms_MY": {
    "name": "Sunting konfigurasi bar navigasi mudah alih",
    "detail_template": "Konfigurasi dikemas kini: nama dasar {{.config_name}}, skop keterlihatan {{.visible_scope}}, entri luaran bar navigasi {{.primary}}, entri pintasan {{.more}}, entri menu halaman Saya {{.me_menu}}",
    "general_terms": [],
    "fields": []
  },
  "pl_PL": {
    "name": "Edytuj konfigurację mobilnego paska nawigacji",
    "detail_template": "Zaktualizowano konfigurację: Nazwa polityki [{{.config_name}}], Zakres widoczności [{{.visible_scope}}], Wejście zewnętrzne na pasku nawigacyjnym [{{.primary}}], Wejście skrótowe [{{.more}}], Pozycja menu strony „Ja” [{{.me_menu}}]",
    "general_terms": [],
    "fields": []
  },
  "pt_BR": {
    "name": "Editar configuração da barra de navegação móvel",
    "detail_template": "Atualizar configuração: Nome da política【{{.config_name}}】, Escopo de visibilidade【{{.visible_scope}}】, Entrada externa da barra de navegação【{{.primary}}】, Entrada de teclas de atalho【{{.more}}】, Entrada do menu da minha página【{{.me_menu}}】",
    "general_terms": [],
    "fields": []
  },
  "pt_PT": {
    "name": "Editar configuração da barra de navegação móvel",
    "detail_template": "Atualizar configuração: Nome da política [{{.config_name}}], Âmbito visível [{{.visible_scope}}], Entrada externa da barra de navegação [{{.primary}}], Entrada de atalho [{{.more}}], Entrada do menu da página \"Eu\" [{{.me_menu}}]",
    "general_terms": [],
    "fields": []
  },
  "ru_RU": {
    "name": "Изменить настройку мобильной панели навигации",
    "detail_template": "Обновление конфигурации: Название политики [{{.config_name}}], Область видимости [{{.visible_scope}}], Внешний вход в навигации [{{.primary}}], Быстрый вход [{{.more}}], Меню профиля [{{.me_menu}}]",
    "general_terms": [],
    "fields": []
  },
  "th_TH": {
    "name": "แก้ไขการกำหนดค่าแถบนำทางบนมือถือ",
    "detail_template": "อัปเดตการกำหนดค่า: ชื่อนโยบาย [{{.config_name}}], ขอบเขตการมองเห็น [{{.visible_scope}}], รายการภายนอกของแถบนำทาง [{{.primary}}], รายการทางลัด [{{.more}}], เมนูหน้า \"ฉัน\" [{{.me_menu}}]",
    "general_terms": [],
    "fields": []
  },
  "vi_VN": {
    "name": "Chỉnh sửa cấu hình thanh điều hướng di động",
    "detail_template": "Đã cập nhật cấu hình: Tên chính sách【{{.config_name}}】, Phạm vi hiển thị【{{.visible_scope}}】, Lối vào ngoài thanh điều hướng【{{.primary}}】, Lối tắt【{{.more}}】, Lối vào menu trang \"Tôi\"【{{.me_menu}}】",
    "general_terms": [],
    "fields": []
  },
  "it_IT": {
    "name": "",
    "detail_template": "",
    "general_terms": [],
    "fields": []
  }
}
```

## 编辑移动端导航栏图标及文案配置

- 标题语料 key：`woa_admin_tab_bar_config_pc_custom_infos`
- 详情语料 key：`woa_admin_tab_bar_config_script_pc_custom_infos`

> ⚠️ 代码里 `..._pc_custom_infos` 与 `..._app_custom_infos` 两条标题语料目前是交叉的（pc 键里存的是移动端文案）；本表按正确语义给出，多语言平台与代码需同步纠正。

```json
{
    "zh_CN": {
      "name": "编辑移动端导航栏图标及文案配置",
      "detail_template": "{{if or .icon_changes .changes}}{{if .icon_changes}}{{range $i, $c := .icon_changes}}{{if $i}} ; {{end}}入口名称【{{$c.name}}】的图标从【{{$c.origin}}】变更为【{{$c.new}}】{{end}}{{if .changes}}，{{end}}{{end}}{{if .changes}}{{range $i, $c := .changes}}{{if $i}} ; {{end}}原{{$c.lang}}【{{$c.origin}}】更换为【{{$c.new}}】{{end}}{{end}}{{else}}{{if .entry_name}}编辑了原【{{.entry_name}}】的配置{{end}}{{end}}",
      "general_terms": [],
      "fields": []
    },
    "zh_HK": {
      "name": "編輯移動裝置版導覽列圖示及文案設定",
      "detail_template": "{{if or .icon_changes .changes}}{{if .icon_changes}}{{range $i, $c := .icon_changes}}{{if $i}} ; {{end}}入口名稱【{{$c.name}}】的圖示從【{{$c.origin}}】變更為【{{$c.new}}】{{end}}{{if .changes}}，{{end}}{{end}}{{if .changes}}{{range $i, $c := .changes}}{{if $i}} ; {{end}}原{{$c.lang}}【{{$c.origin}}】更換為【{{$c.new}}】{{end}}{{end}}{{else}}{{if .entry_name}}編輯了原「{{.entry_name}}」的設定{{end}}{{end}}",
      "general_terms": [],
      "fields": []
    },
    "zh_TW": {
      "name": "編輯行動端導覽列圖示及文案設定",
      "detail_template": "{{if or .icon_changes .changes}}{{if .icon_changes}}{{range $i, $c := .icon_changes}}{{if $i}} ; {{end}}入口名稱【{{$c.name}}】的圖示從【{{$c.origin}}】變更為【{{$c.new}}】{{end}}{{if .changes}}，{{end}}{{end}}{{if .changes}}{{range $i, $c := .changes}}{{if $i}} ; {{end}}原{{$c.lang}}【{{$c.origin}}】更換為【{{$c.new}}】{{end}}{{end}}{{else}}{{if .entry_name}}編輯了原【{{.entry_name}}】的設定{{end}}{{end}}",
      "general_terms": [],
      "fields": []
    },
    "ar_SA": {
      "name": "تحرير تكوين الأيقونة والنص في شريط تنقل الهاتف المحمول",
      "detail_template": "{{if or .icon_changes .changes}}{{if .icon_changes}}{{range $i, $c := .icon_changes}}{{if $i}} ; {{end}}تم تغيير أيقونة اسم الإدخال \\\"{{$c.name}}\\\" من \\\"{{$c.origin}}\\\" إلى \\\"{{$c.new}}\\\"{{end}}{{if .changes}}, {{end}}{{end}}{{if .changes}}{{range $i, $c := .changes}}{{if $i}} ; {{end}}تم تغيير {{$c.lang}} الأصلية \\\"{{$c.origin}}\\\" إلى \\\"{{$c.new}}\\\"{{end}}{{end}}{{else}}{{if .entry_name}}تم تحرير تكوين المدخل الأصلي [{{.entry_name}}]{{end}}{{end}}",
      "general_terms": [],
      "fields": []
    },
    "de_DE": {
      "name": "Symbol- und Textkonfiguration der Mobile-Navigationsleiste bearbeiten",
      "detail_template": "{{if or .icon_changes .changes}}{{if .icon_changes}}{{range $i, $c := .icon_changes}}{{if $i}} ; {{end}}Symbol des Eintragsnamens 【{{$c.name}}】 von 【{{$c.origin}}】 in 【{{$c.new}}】 geändert{{end}}{{if .changes}}, {{end}}{{end}}{{if .changes}}{{range $i, $c := .changes}}{{if $i}} ; {{end}}Original-{{$c.lang}} „{{$c.origin}}“ in „{{$c.new}}“ geändert{{end}}{{end}}{{else}}{{if .entry_name}}Konfiguration für das Original [{{.entry_name}}] bearbeitet{{end}}{{end}}",
      "general_terms": [],
      "fields": []
    },
    "en_US": {
      "name": "Edit Mobile Navigation Bar icon and text configuration",
      "detail_template": "{{if or .icon_changes .changes}}{{if .icon_changes}}{{range $i, $c := .icon_changes}}{{if $i}} ; {{end}}Icon for entry \\\"{{$c.name}}\\\" changed from \\\"{{$c.origin}}\\\" to \\\"{{$c.new}}\\\"{{end}}{{if .changes}}, {{end}}{{end}}{{if .changes}}{{range $i, $c := .changes}}{{if $i}} ; {{end}}Original {{$c.lang}} \\\"{{$c.origin}}\\\" changed to \\\"{{$c.new}}\\\"{{end}}{{end}}{{else}}{{if .entry_name}}Edited configuration for the original [{{.entry_name}}]{{end}}{{end}}",
      "general_terms": [],
      "fields": []
    },
    "es_ES": {
      "name": "Editar la configuración de icono y texto de la barra de navegación móvil",
      "detail_template": "{{if or .icon_changes .changes}}{{if .icon_changes}}{{range $i, $c := .icon_changes}}{{if $i}} ; {{end}}Se ha cambiado el icono de la entrada 【{{$c.name}}】 de 【{{$c.origin}}】 a 【{{$c.new}}】{{end}}{{if .changes}}, {{end}}{{end}}{{if .changes}}{{range $i, $c := .changes}}{{if $i}} ; {{end}}Se ha cambiado el {{$c.lang}} original de \\\"{{$c.origin}}\\\" a \\\"{{$c.new}}\\\"{{end}}{{end}}{{else}}{{if .entry_name}}Se editó la configuración del [{{.entry_name}}] original{{end}}{{end}}",
      "general_terms": [],
      "fields": []
    },
    "es_MX": {
      "name": "Editar configuración de iconos y texto de la barra de navegación móvil",
      "detail_template": "{{if or .icon_changes .changes}}{{if .icon_changes}}{{range $i, $c := .icon_changes}}{{if $i}} ; {{end}}Se cambió el icono de la entrada \\\"{{$c.name}}\\\" de \\\"{{$c.origin}}\\\" a \\\"{{$c.new}}\\\"{{end}}{{if .changes}}, {{end}}{{end}}{{if .changes}}{{range $i, $c := .changes}}{{if $i}} ; {{end}}El {{$c.lang}} original \\\"{{$c.origin}}\\\" cambió a \\\"{{$c.new}}\\\"{{end}}{{end}}{{else}}{{if .entry_name}}Configuración editada para el original [{{.entry_name}}]{{end}}{{end}}",
      "general_terms": [],
      "fields": []
    },
    "fr_CA": {
      "name": "",
      "detail_template": "{{if or .icon_changes .changes}}{{if .icon_changes}}{{range $i, $c := .icon_changes}}{{if $i}} ; {{end}}Modification de l'icône de l'entrée « {{$c.name}} » de « {{$c.origin}} » à « {{$c.new}} »{{end}}{{if .changes}}, {{end}}{{end}}{{if .changes}}{{range $i, $c := .changes}}{{if $i}} ; {{end}}Le {{$c.lang}} d'origine « {{$c.origin}} » a été remplacé par « {{$c.new}} »{{end}}{{end}}{{else}}{{if .entry_name}}Configuration modifiée pour [{{.entry_name}}] d'origine{{end}}{{end}}",
      "general_terms": [],
      "fields": []
    },
    "fr_FR": {
      "name": "Modifier les paramètres des icônes et du texte de la barre de navigation mobile",
      "detail_template": "{{if or .icon_changes .changes}}{{if .icon_changes}}{{range $i, $c := .icon_changes}}{{if $i}} ; {{end}}L'icône de l'entrée 【{{$c.name}}】 est passée de 【{{$c.origin}}】 à 【{{$c.new}}】{{end}}{{if .changes}}, {{end}}{{end}}{{if .changes}}{{range $i, $c := .changes}}{{if $i}} ; {{end}}A modifié {{$c.lang}} d'origine de « {{$c.origin}} » à « {{$c.new}} »{{end}}{{end}}{{else}}{{if .entry_name}}Configuration modifiée pour l'original [{{.entry_name}}]{{end}}{{end}}",
      "general_terms": [],
      "fields": []
    },
    "id_ID": {
      "name": "Edit Konfigurasi Ikon dan Teks Bar Navigasi Mobile",
      "detail_template": "{{if or .icon_changes .changes}}{{if .icon_changes}}{{range $i, $c := .icon_changes}}{{if $i}} ; {{end}}Ikon entri [{{$c.name}}] diubah dari [{{$c.origin}}] menjadi [{{$c.new}}]{{end}}{{if .changes}}, {{end}}{{end}}{{if .changes}}{{range $i, $c := .changes}}{{if $i}} ; {{end}}Mengubah {{$c.lang}} asli dari \\\"{{$c.origin}}\\\" ke \\\"{{$c.new}}\\\"{{end}}{{end}}{{else}}{{if .entry_name}}Mengedit konfigurasi [{{.entry_name}}] asli{{end}}{{end}}",
      "general_terms": [],
      "fields": []
    },
    "ja_JP": {
      "name": "モバイル版ナビゲーションバーのアイコン・テキスト設定を編集",
      "detail_template": "{{if or .icon_changes .changes}}{{if .icon_changes}}{{range $i, $c := .icon_changes}}{{if $i}} ; {{end}}エントリ名【{{$c.name}}】のアイコンが【{{$c.origin}}】から【{{$c.new}}】に変更されました{{end}}{{if .changes}}、{{end}}{{end}}{{if .changes}}{{range $i, $c := .changes}}{{if $i}} ; {{end}}元の{{$c.lang}}「{{$c.origin}}」が「{{$c.new}}」に変更されました{{end}}{{end}}{{else}}{{if .entry_name}}元の【{{.entry_name}}】の設定を編集{{end}}{{end}}",
      "general_terms": [],
      "fields": []
    },
    "ko_KR": {
      "name": "모바일 내비게이션 바 아이콘 및 문구 설정 편집",
      "detail_template": "{{if or .icon_changes .changes}}{{if .icon_changes}}{{range $i, $c := .icon_changes}}{{if $i}} ; {{end}}진입점 이름 [{{$c.name}}]의 아이콘이 [{{$c.origin}}]에서 [{{$c.new}}](으)로 변경되었습니다{{end}}{{if .changes}}, {{end}}{{end}}{{if .changes}}{{range $i, $c := .changes}}{{if $i}} ; {{end}}기존 {{$c.lang}} [{{$c.origin}}]이(가) [{{$c.new}}](으)로 변경되었습니다{{end}}{{end}}{{else}}{{if .entry_name}}기존 【{{.entry_name}}】의 설정을 편집했습니다{{end}}{{end}}",
      "general_terms": [],
      "fields": []
    },
    "ms_MY": {
      "name": "Sunting Konfigurasi Ikon dan Teks Bar Navigasi Mudah Alih",
      "detail_template": "{{if or .icon_changes .changes}}{{if .icon_changes}}{{range $i, $c := .icon_changes}}{{if $i}} ; {{end}}Ikon bagi nama entri [{{$c.name}}] telah ditukar daripada [{{$c.origin}}] kepada [{{$c.new}}]{{end}}{{if .changes}}, {{end}}{{end}}{{if .changes}}{{range $i, $c := .changes}}{{if $i}} ; {{end}}{{$c.lang}} asal \\\"{{$c.origin}}\\\" ditukar kepada \\\"{{$c.new}}\\\"{{end}}{{end}}{{else}}{{if .entry_name}}Mengedit konfigurasi untuk [{{.entry_name}}] asal{{end}}{{end}}",
      "general_terms": [],
      "fields": []
    },
    "pl_PL": {
      "name": "Edytowano konfigurację ikon i tekstu paska nawigacji mobilnej",
      "detail_template": "{{if or .icon_changes .changes}}{{if .icon_changes}}{{range $i, $c := .icon_changes}}{{if $i}} ; {{end}}Ikona wpisu \\\"{{$c.name}}\\\" została zmieniona z \\\"{{$c.origin}}\\\" na \\\"{{$c.new}}\\\"{{end}}{{if .changes}}, {{end}}{{end}}{{if .changes}}{{range $i, $c := .changes}}{{if $i}} ; {{end}}Oryginalny {{$c.lang}} \\\"{{$c.origin}}\\\" został zmieniony na \\\"{{$c.new}}\\\"{{end}}{{end}}{{else}}{{if .entry_name}}Edytowano konfigurację dla pierwotnego [{{.entry_name}}]{{end}}{{end}}",
      "general_terms": [],
      "fields": []
    },
    "pt_BR": {
      "name": "Edição da configuração de ícones e texto da barra de navegação mobile",
      "detail_template": "{{if or .icon_changes .changes}}{{if .icon_changes}}{{range $i, $c := .icon_changes}}{{if $i}} ; {{end}}O ícone do nome da entrada 【{{$c.name}}】 foi alterado de 【{{$c.origin}}】 para 【{{$c.new}}】{{end}}{{if .changes}}, {{end}}{{end}}{{if .changes}}{{range $i, $c := .changes}}{{if $i}} ; {{end}}O {{$c.lang}} original \\\"{{$c.origin}}\\\" foi alterado para \\\"{{$c.new}}\\\"{{end}}{{end}}{{else}}{{if .entry_name}}Editou a configuração do [{{.entry_name}}] original{{end}}{{end}}",
      "general_terms": [],
      "fields": []
    },
    "pt_PT": {
      "name": "Configuração de ícone e texto da Barra de Navegação de Telemóvel editada",
      "detail_template": "{{if or .icon_changes .changes}}{{if .icon_changes}}{{range $i, $c := .icon_changes}}{{if $i}} ; {{end}}O ícone da entrada \\\"{{$c.name}}\\\" foi alterado de \\\"{{$c.origin}}\\\" para \\\"{{$c.new}}\\\"{{end}}{{if .changes}}, {{end}}{{end}}{{if .changes}}{{range $i, $c := .changes}}{{if $i}} ; {{end}}O original {{$c.lang}} \\\"{{$c.origin}}\\\" foi substituído por \\\"{{$c.new}}\\\"{{end}}{{end}}{{else}}{{if .entry_name}}Configuração editada do original [{{.entry_name}}]{{end}}{{end}}",
      "general_terms": [],
      "fields": []
    },
    "ru_RU": {
      "name": "Настроить значки и текст панели навигации для мобильных устройств",
      "detail_template": "{{if or .icon_changes .changes}}{{if .icon_changes}}{{range $i, $c := .icon_changes}}{{if $i}} ; {{end}}Изменен значок записи [{{$c.name}}] с [{{$c.origin}}] на [{{$c.new}}]{{end}}{{if .changes}}, {{end}}{{end}}{{if .changes}}{{range $i, $c := .changes}}{{if $i}} ; {{end}}Исходный {{$c.lang}} \\\"{{$c.origin}}\\\" изменён на \\\"{{$c.new}}\\\"{{end}}{{end}}{{else}}{{if .entry_name}}Изменена конфигурация для исходного [{{.entry_name}}]{{end}}{{end}}",
      "general_terms": [],
      "fields": []
    },
    "th_TH": {
      "name": "แก้ไขการกำหนดค่าไอคอนและข้อความของแถบการนำทางบนมือถือ",
      "detail_template": "{{if or .icon_changes .changes}}{{if .icon_changes}}{{range $i, $c := .icon_changes}}{{if $i}} ; {{end}}ไอคอนของรายการ 【{{$c.name}}】 เปลี่ยนจาก 【{{$c.origin}}】 เป็น 【{{$c.new}}】{{end}}{{if .changes}}, {{end}}{{end}}{{if .changes}}{{range $i, $c := .changes}}{{if $i}} ; {{end}}{{$c.lang}} เดิม \\\"{{$c.origin}}\\\" เปลี่ยนเป็น \\\"{{$c.new}}\\\"{{end}}{{end}}{{else}}{{if .entry_name}}แก้ไขการกำหนดค่าของ [{{.entry_name}}] เดิม{{end}}{{end}}",
      "general_terms": [],
      "fields": []
    },
    "vi_VN": {
      "name": "Chỉnh sửa cấu hình biểu tượng và văn bản của thanh điều hướng Di động",
      "detail_template": "{{if or .icon_changes .changes}}{{if .icon_changes}}{{range $i, $c := .icon_changes}}{{if $i}} ; {{end}}Biểu tượng của tên mục nhập [{{$c.name}}] đã được đổi từ [{{$c.origin}}] thành [{{$c.new}}]{{end}}{{if .changes}}, {{end}}{{end}}{{if .changes}}{{range $i, $c := .changes}}{{if $i}} ; {{end}}{{$c.lang}} gốc \\\"{{$c.origin}}\\\" đã thay đổi thành \\\"{{$c.new}}\\\"{{end}}{{end}}{{else}}{{if .entry_name}}Đã chỉnh sửa cấu hình cho [{{.entry_name}}] gốc{{end}}{{end}}",
      "general_terms": [],
      "fields": []
    },
    "it_IT": {
      "name": "",
      "detail_template": "",
      "general_terms": [],
      "fields": []
    }
  }
```

## 编辑桌面端导航栏图标及文案配置

- 标题语料 key：`woa_admin_tab_bar_config_app_custom_infos`
- 详情语料 key：`woa_admin_tab_bar_config_script_app_custom_infos`

> ⚠️ 同上：本条使用当前 `..._pc_custom_infos` 里的移动端文案，平台侧应落在 `..._app_custom_infos` 上。

```json
{
    "zh_CN": {
      "name": "编辑桌面端导航栏图标及文案配置",
      "detail_template": "{{if or .icon_changes .changes}}{{if .icon_changes}}{{range $i, $c := .icon_changes}}{{if $i}} ; {{end}}入口名称【{{$c.name}}】的图标从【{{$c.origin}}】变更为【{{$c.new}}】{{end}}{{if .changes}}，{{end}}{{end}}{{if .changes}}{{range $i, $c := .changes}}{{if $i}} ; {{end}}原{{$c.lang}}【{{$c.origin}}】更换为【{{$c.new}}】{{end}}{{end}}{{else}}{{if .entry_name}}编辑了原【{{.entry_name}}】的配置{{end}}{{end}}",
      "general_terms": [],
      "fields": []
    },
    "zh_HK": {
      "name": "編輯電腦版導覽列圖示及文案設定",
      "detail_template": "{{if or .icon_changes .changes}}{{if .icon_changes}}{{range $i, $c := .icon_changes}}{{if $i}} ; {{end}}入口名稱【{{$c.name}}】的圖示從【{{$c.origin}}】變更為【{{$c.new}}】{{end}}{{if .changes}}，{{end}}{{end}}{{if .changes}}{{range $i, $c := .changes}}{{if $i}} ; {{end}}原{{$c.lang}}【{{$c.origin}}】更換為【{{$c.new}}】{{end}}{{end}}{{else}}{{if .entry_name}}編輯了原「{{.entry_name}}」的設定{{end}}{{end}}",
      "general_terms": [],
      "fields": []
    },
    "zh_TW": {
      "name": "編輯桌面端導覽列圖示及文案設定",
      "detail_template": "{{if or .icon_changes .changes}}{{if .icon_changes}}{{range $i, $c := .icon_changes}}{{if $i}} ; {{end}}入口名稱【{{$c.name}}】的圖示從【{{$c.origin}}】變更為【{{$c.new}}】{{end}}{{if .changes}}，{{end}}{{end}}{{if .changes}}{{range $i, $c := .changes}}{{if $i}} ; {{end}}原{{$c.lang}}【{{$c.origin}}】更換為【{{$c.new}}】{{end}}{{end}}{{else}}{{if .entry_name}}編輯了原【{{.entry_name}}】的設定{{end}}{{end}}",
      "general_terms": [],
      "fields": []
    },
    "ar_SA": {
      "name": "تحرير تكوين الأيقونة والنص في شريط تنقل سطح المكتب",
      "detail_template": "{{if or .icon_changes .changes}}{{if .icon_changes}}{{range $i, $c := .icon_changes}}{{if $i}} ; {{end}}تم تغيير أيقونة اسم الإدخال \\\"{{$c.name}}\\\" من \\\"{{$c.origin}}\\\" إلى \\\"{{$c.new}}\\\"{{end}}{{if .changes}}, {{end}}{{end}}{{if .changes}}{{range $i, $c := .changes}}{{if $i}} ; {{end}}تم تغيير {{$c.lang}} الأصلية \\\"{{$c.origin}}\\\" إلى \\\"{{$c.new}}\\\"{{end}}{{end}}{{else}}{{if .entry_name}}تم تحرير تكوين المدخل الأصلي [{{.entry_name}}]{{end}}{{end}}",
      "general_terms": [],
      "fields": []
    },
    "de_DE": {
      "name": "Symbol- und Textkonfiguration der Desktop-Navigationsleiste bearbeiten",
      "detail_template": "{{if or .icon_changes .changes}}{{if .icon_changes}}{{range $i, $c := .icon_changes}}{{if $i}} ; {{end}}Symbol des Eintragsnamens 【{{$c.name}}】 von 【{{$c.origin}}】 in 【{{$c.new}}】 geändert{{end}}{{if .changes}}, {{end}}{{end}}{{if .changes}}{{range $i, $c := .changes}}{{if $i}} ; {{end}}Original-{{$c.lang}} „{{$c.origin}}“ in „{{$c.new}}“ geändert{{end}}{{end}}{{else}}{{if .entry_name}}Konfiguration für das Original [{{.entry_name}}] bearbeitet{{end}}{{end}}",
      "general_terms": [],
      "fields": []
    },
    "en_US": {
      "name": "Edit Desktop Navigation Bar icon and text configuration",
      "detail_template": "{{if or .icon_changes .changes}}{{if .icon_changes}}{{range $i, $c := .icon_changes}}{{if $i}} ; {{end}}Icon for entry \\\"{{$c.name}}\\\" changed from \\\"{{$c.origin}}\\\" to \\\"{{$c.new}}\\\"{{end}}{{if .changes}}, {{end}}{{end}}{{if .changes}}{{range $i, $c := .changes}}{{if $i}} ; {{end}}Original {{$c.lang}} \\\"{{$c.origin}}\\\" changed to \\\"{{$c.new}}\\\"{{end}}{{end}}{{else}}{{if .entry_name}}Edited configuration for the original [{{.entry_name}}]{{end}}{{end}}",
      "general_terms": [],
      "fields": []
    },
    "es_ES": {
      "name": "Editar la configuración de icono y texto de la barra de navegación de escritorio",
      "detail_template": "{{if or .icon_changes .changes}}{{if .icon_changes}}{{range $i, $c := .icon_changes}}{{if $i}} ; {{end}}Se ha cambiado el icono de la entrada 【{{$c.name}}】 de 【{{$c.origin}}】 a 【{{$c.new}}】{{end}}{{if .changes}}, {{end}}{{end}}{{if .changes}}{{range $i, $c := .changes}}{{if $i}} ; {{end}}Se ha cambiado el {{$c.lang}} original de \\\"{{$c.origin}}\\\" a \\\"{{$c.new}}\\\"{{end}}{{end}}{{else}}{{if .entry_name}}Se editó la configuración del [{{.entry_name}}] original{{end}}{{end}}",
      "general_terms": [],
      "fields": []
    },
    "es_MX": {
      "name": "Editar configuración de iconos y texto de la barra de navegación de escritorio",
      "detail_template": "{{if or .icon_changes .changes}}{{if .icon_changes}}{{range $i, $c := .icon_changes}}{{if $i}} ; {{end}}Se cambió el icono de la entrada \\\"{{$c.name}}\\\" de \\\"{{$c.origin}}\\\" a \\\"{{$c.new}}\\\"{{end}}{{if .changes}}, {{end}}{{end}}{{if .changes}}{{range $i, $c := .changes}}{{if $i}} ; {{end}}El {{$c.lang}} original \\\"{{$c.origin}}\\\" cambió a \\\"{{$c.new}}\\\"{{end}}{{end}}{{else}}{{if .entry_name}}Configuración editada para el original [{{.entry_name}}]{{end}}{{end}}",
      "general_terms": [],
      "fields": []
    },
    "fr_CA": {
      "name": "",
      "detail_template": "{{if or .icon_changes .changes}}{{if .icon_changes}}{{range $i, $c := .icon_changes}}{{if $i}} ; {{end}}Modification de l'icône de l'entrée « {{$c.name}} » de « {{$c.origin}} » à « {{$c.new}} »{{end}}{{if .changes}}, {{end}}{{end}}{{if .changes}}{{range $i, $c := .changes}}{{if $i}} ; {{end}}Le {{$c.lang}} d'origine « {{$c.origin}} » a été remplacé par « {{$c.new}} »{{end}}{{end}}{{else}}{{if .entry_name}}Configuration modifiée pour [{{.entry_name}}] d'origine{{end}}{{end}}",
      "general_terms": [],
      "fields": []
    },
    "fr_FR": {
      "name": "Modifier les paramètres des icônes et du texte de la barre de navigation de bureau",
      "detail_template": "{{if or .icon_changes .changes}}{{if .icon_changes}}{{range $i, $c := .icon_changes}}{{if $i}} ; {{end}}L'icône de l'entrée 【{{$c.name}}】 est passée de 【{{$c.origin}}】 à 【{{$c.new}}】{{end}}{{if .changes}}, {{end}}{{end}}{{if .changes}}{{range $i, $c := .changes}}{{if $i}} ; {{end}}A modifié {{$c.lang}} d'origine de « {{$c.origin}} » à « {{$c.new}} »{{end}}{{end}}{{else}}{{if .entry_name}}Configuration modifiée pour l'original [{{.entry_name}}]{{end}}{{end}}",
      "general_terms": [],
      "fields": []
    },
    "id_ID": {
      "name": "Edit Konfigurasi Ikon dan Teks Bar Navigasi Desktop",
      "detail_template": "{{if or .icon_changes .changes}}{{if .icon_changes}}{{range $i, $c := .icon_changes}}{{if $i}} ; {{end}}Ikon entri [{{$c.name}}] diubah dari [{{$c.origin}}] menjadi [{{$c.new}}]{{end}}{{if .changes}}, {{end}}{{end}}{{if .changes}}{{range $i, $c := .changes}}{{if $i}} ; {{end}}Mengubah {{$c.lang}} asli dari \\\"{{$c.origin}}\\\" ke \\\"{{$c.new}}\\\"{{end}}{{end}}{{else}}{{if .entry_name}}Mengedit konfigurasi [{{.entry_name}}] asli{{end}}{{end}}",
      "general_terms": [],
      "fields": []
    },
    "ja_JP": {
      "name": "デスクトップ版ナビゲーションバーのアイコン・テキスト設定を編集",
      "detail_template": "{{if or .icon_changes .changes}}{{if .icon_changes}}{{range $i, $c := .icon_changes}}{{if $i}} ; {{end}}エントリ名【{{$c.name}}】のアイコンが【{{$c.origin}}】から【{{$c.new}}】に変更されました{{end}}{{if .changes}}、{{end}}{{end}}{{if .changes}}{{range $i, $c := .changes}}{{if $i}} ; {{end}}元の{{$c.lang}}「{{$c.origin}}」が「{{$c.new}}」に変更されました{{end}}{{end}}{{else}}{{if .entry_name}}元の【{{.entry_name}}】の設定を編集{{end}}{{end}}",
      "general_terms": [],
      "fields": []
    },
    "ko_KR": {
      "name": "데스크톱 내비게이션 바 아이콘 및 문구 설정 편집",
      "detail_template": "{{if or .icon_changes .changes}}{{if .icon_changes}}{{range $i, $c := .icon_changes}}{{if $i}} ; {{end}}진입점 이름 [{{$c.name}}]의 아이콘이 [{{$c.origin}}]에서 [{{$c.new}}](으)로 변경되었습니다{{end}}{{if .changes}}, {{end}}{{end}}{{if .changes}}{{range $i, $c := .changes}}{{if $i}} ; {{end}}기존 {{$c.lang}} [{{$c.origin}}]이(가) [{{$c.new}}](으)로 변경되었습니다{{end}}{{end}}{{else}}{{if .entry_name}}기존 【{{.entry_name}}】의 설정을 편집했습니다{{end}}{{end}}",
      "general_terms": [],
      "fields": []
    },
    "ms_MY": {
      "name": "Sunting Konfigurasi Ikon dan Teks Bar Navigasi Mudah Alih",
      "detail_template": "{{if or .icon_changes .changes}}{{if .icon_changes}}{{range $i, $c := .icon_changes}}{{if $i}} ; {{end}}Ikon bagi nama entri [{{$c.name}}] telah ditukar daripada [{{$c.origin}}] kepada [{{$c.new}}]{{end}}{{if .changes}}, {{end}}{{end}}{{if .changes}}{{range $i, $c := .changes}}{{if $i}} ; {{end}}{{$c.lang}} asal \\\"{{$c.origin}}\\\" ditukar kepada \\\"{{$c.new}}\\\"{{end}}{{end}}{{else}}{{if .entry_name}}Mengedit konfigurasi untuk [{{.entry_name}}] asal{{end}}{{end}}",
      "general_terms": [],
      "fields": []
    },
    "pl_PL": {
      "name": "Edytowano konfigurację ikon i tekstu paska nawigacji na pulpicie",
      "detail_template": "{{if or .icon_changes .changes}}{{if .icon_changes}}{{range $i, $c := .icon_changes}}{{if $i}} ; {{end}}Ikona wpisu \\\"{{$c.name}}\\\" została zmieniona z \\\"{{$c.origin}}\\\" na \\\"{{$c.new}}\\\"{{end}}{{if .changes}}, {{end}}{{end}}{{if .changes}}{{range $i, $c := .changes}}{{if $i}} ; {{end}}Oryginalny {{$c.lang}} \\\"{{$c.origin}}\\\" został zmieniony na \\\"{{$c.new}}\\\"{{end}}{{end}}{{else}}{{if .entry_name}}Edytowano konfigurację dla pierwotnego [{{.entry_name}}]{{end}}{{end}}",
      "general_terms": [],
      "fields": []
    },
    "pt_BR": {
      "name": "Edição da configuração de ícones e texto da barra de navegação do desktop",
      "detail_template": "{{if or .icon_changes .changes}}{{if .icon_changes}}{{range $i, $c := .icon_changes}}{{if $i}} ; {{end}}O ícone do nome da entrada 【{{$c.name}}】 foi alterado de 【{{$c.origin}}】 para 【{{$c.new}}】{{end}}{{if .changes}}, {{end}}{{end}}{{if .changes}}{{range $i, $c := .changes}}{{if $i}} ; {{end}}O {{$c.lang}} original \\\"{{$c.origin}}\\\" foi alterado para \\\"{{$c.new}}\\\"{{end}}{{end}}{{else}}{{if .entry_name}}Editou a configuração do [{{.entry_name}}] original{{end}}{{end}}",
      "general_terms": [],
      "fields": []
    },
    "pt_PT": {
      "name": "Configuração de ícone e texto da Barra de Navegação do Computador editada",
      "detail_template": "{{if or .icon_changes .changes}}{{if .icon_changes}}{{range $i, $c := .icon_changes}}{{if $i}} ; {{end}}O ícone da entrada \\\"{{$c.name}}\\\" foi alterado de \\\"{{$c.origin}}\\\" para \\\"{{$c.new}}\\\"{{end}}{{if .changes}}, {{end}}{{end}}{{if .changes}}{{range $i, $c := .changes}}{{if $i}} ; {{end}}O original {{$c.lang}} \\\"{{$c.origin}}\\\" foi substituído por \\\"{{$c.new}}\\\"{{end}}{{end}}{{else}}{{if .entry_name}}Configuração editada do original [{{.entry_name}}]{{end}}{{end}}",
      "general_terms": [],
      "fields": []
    },
    "ru_RU": {
      "name": "Настроить значки и текст панели навигации для ПК",
      "detail_template": "{{if or .icon_changes .changes}}{{if .icon_changes}}{{range $i, $c := .icon_changes}}{{if $i}} ; {{end}}Изменен значок записи [{{$c.name}}] с [{{$c.origin}}] на [{{$c.new}}]{{end}}{{if .changes}}, {{end}}{{end}}{{if .changes}}{{range $i, $c := .changes}}{{if $i}} ; {{end}}Исходный {{$c.lang}} \\\"{{$c.origin}}\\\" изменён на \\\"{{$c.new}}\\\"{{end}}{{end}}{{else}}{{if .entry_name}}Изменена конфигурация для исходного [{{.entry_name}}]{{end}}{{end}}",
      "general_terms": [],
      "fields": []
    },
    "th_TH": {
      "name": "แก้ไขการกำหนดค่าไอคอนและข้อความของแถบการนำทางบนเดสก์ท็อป",
      "detail_template": "{{if or .icon_changes .changes}}{{if .icon_changes}}{{range $i, $c := .icon_changes}}{{if $i}} ; {{end}}ไอคอนของรายการ 【{{$c.name}}】 เปลี่ยนจาก 【{{$c.origin}}】 เป็น 【{{$c.new}}】{{end}}{{if .changes}}, {{end}}{{end}}{{if .changes}}{{range $i, $c := .changes}}{{if $i}} ; {{end}}{{$c.lang}} เดิม \\\"{{$c.origin}}\\\" เปลี่ยนเป็น \\\"{{$c.new}}\\\"{{end}}{{end}}{{else}}{{if .entry_name}}แก้ไขการกำหนดค่าของ [{{.entry_name}}] เดิม{{end}}{{end}}",
      "general_terms": [],
      "fields": []
    },
    "vi_VN": {
      "name": "Chỉnh sửa cấu hình biểu tượng và văn bản của thanh điều hướng Desktop",
      "detail_template": "{{if or .icon_changes .changes}}{{if .icon_changes}}{{range $i, $c := .icon_changes}}{{if $i}} ; {{end}}Biểu tượng của tên mục nhập [{{$c.name}}] đã được đổi từ [{{$c.origin}}] thành [{{$c.new}}]{{end}}{{if .changes}}, {{end}}{{end}}{{if .changes}}{{range $i, $c := .changes}}{{if $i}} ; {{end}}{{$c.lang}} gốc \\\"{{$c.origin}}\\\" đã thay đổi thành \\\"{{$c.new}}\\\"{{end}}{{end}}{{else}}{{if .entry_name}}Đã chỉnh sửa cấu hình cho [{{.entry_name}}] gốc{{end}}{{end}}",
      "general_terms": [],
      "fields": []
    },
    "it_IT": {
      "name": "",
      "detail_template": "",
      "general_terms": [],
      "fields": []
    }
  }
```
