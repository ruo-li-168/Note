package workbench

import (
	"encoding/base64"
	"errors"
	"testing"

	i18n_mod "ksogit.kingsoft.net/chat/woa-portal-workbench/internal/portalworkbench/comm/old_admin/i18n"
	workspace_mod "ksogit.kingsoft.net/chat/woa-portal-workbench/internal/portalworkbench/comm/old_admin/workspace"
	"ksogit.kingsoft.net/chat/woa-portal-workbench/internal/portalworkbench/conf"
	"ksogit.kingsoft.net/chat/woa-portal-workbench/internal/portalworkbench/global"

	. "github.com/smartystreets/goconvey/convey"

	"context"
	"encoding/json"
	"reflect"
	"regexp"

	settingv3 "ksogit.kingsoft.net/chat/idl-go/api/setting/v3"
	userv3 "ksogit.kingsoft.net/chat/idl-go/api/user/v3"
	kcontexts "ksogit.kingsoft.net/chat/lib/contexts"
	"ksogit.kingsoft.net/chat/lib/encryption"
	libErr "ksogit.kingsoft.net/chat/lib/errors"
	"ksogit.kingsoft.net/chat/lib/statexchange"
	"ksogit.kingsoft.net/chat/udm/api/wpsplus"
	udmProxy "ksogit.kingsoft.net/chat/udm/proxy"
	workbench_mod "ksogit.kingsoft.net/chat/woa-portal-workbench/internal/portalworkbench/comm/old_admin/custom_workbench"
	"ksogit.kingsoft.net/chat/woa-portal-workbench/internal/portalworkbench/comm/old_admin/model"
	"ksogit.kingsoft.net/chat/woa-portal-workbench/internal/portalworkbench/comm/old_admin/pkg/error/admin"
	wpsplus_mod "ksogit.kingsoft.net/chat/woa-portal-workbench/internal/portalworkbench/comm/old_admin/wpsplus"
	"ksogit.kingsoft.net/chat/woa-portal-workbench/internal/portalworkbench/domain/repo"
	cwdao "ksogit.kingsoft.net/chat/woa-portal-workbench/internal/portalworkbench/infra/dao/custom_workbench"
	rpc "ksogit.kingsoft.net/chat/woa-portal-workbench/internal/portalworkbench/infra/rpc"
	"ksogit.kingsoft.net/kgo/pkg"
)

var (
	workbenchId = int64(1)
	//content:     "{\"type\":\"Root\",\"id\":\"root\",\"props\":{},\"children\":[{\"type\":\"BlockPCHeader\",\"id\":\"BlockPCHeader_1\",\"props\":{\"header_props\":{\"all_buttons\":[{\"enable\":true,\"key\":\"allApp\",\"name\":\"所有应用\",\"pc_open_mode\":1,\"url\":\"\"},{\"enable\":true,\"key\":\"createApp\",\"name\":\"应用开发\",\"pc_open_mode\":1,\"url\":\"\"},{\"enable\":true,\"key\":\"manageApp\",\"name\":\"应用管理\",\"pc_open_mode\":1,\"url\":\"\"},{\"enable\":true,\"key\":\"groupSetting\",\"name\":\"设置\",\"pc_open_mode\":1,\"url\":\"\"},{\"enable\":false,\"key\":\"getApps\",\"name\":\"获取应用\",\"pc_open_mode\":2,\"url\":\"\"},{\"enable\":false,\"key\":\"customApp\",\"name\":\"搭建应用\",\"pc_open_mode\":2,\"url\":\"\"}],\"buttons\":[{\"key\":\"allApp\",\"name\":\"所有应用\",\"pc_open_mode\":1,\"url\":\"\"},{\"key\":\"createApp\",\"name\":\"应用开发\",\"pc_open_mode\":1,\"url\":\"\"},{\"key\":\"manageApp\",\"name\":\"应用管理\",\"pc_open_mode\":1,\"url\":\"\"},{\"key\":\"groupSetting\",\"name\":\"设置\",\"pc_open_mode\":1,\"url\":\"\"}]}}},{\"type\":\"Layout\",\"id\":\"Layout-17115471592394\",\"props\":{\"layout_setting\":{\"style\":{\"boxSizing\":\"border-box\",\"marginBottom\":\"20px\",\"marginLeft\":\"auto\",\"marginRight\":\"auto\",\"marginTop\":\"16px\",\"maxWidth\":\"1858px\",\"paddingLeft\":\"32px\",\"paddingRight\":\"32px\"}}},\"children\":[{\"type\":\"BlockContainer\",\"id\":\"BlockContainer-17115471592395\",\"props\":{},\"children\":[{\"type\":\"BlockAppListFluid\",\"id\":\"9563\",\"props\":{\"block_props\":{\"block_id\":\"9563\",\"status\":0},\"editor_props\":{\"show_header\":true,\"style\":{\"height\":\"auto\"},\"title\":\"系统应用列表\",\"title_url\":\"\"}}}]}]},{\"type\":\"Layout\",\"id\":\"Layout-17115472300156\",\"props\":{\"layout_setting\":{\"style\":{\"boxSizing\":\"border-box\",\"marginBottom\":\"20px\",\"marginLeft\":\"auto\",\"marginRight\":\"auto\",\"marginTop\":\"16px\",\"maxWidth\":\"1858px\",\"paddingLeft\":\"32px\",\"paddingRight\":\"32px\"}}},\"children\":[{\"type\":\"BlockContainer\",\"id\":\"BlockContainer-17115472300157\",\"props\":{},\"children\":[{\"type\":\"BlockArticleList\",\"id\":\"9564\",\"props\":{\"block_props\":{\"block_id\":\"9564\",\"status\":0,\"template_config\":{\"display_content\":[0],\"display_mode\":0}},\"editor_props\":{\"show_header\":true,\"style\":{\"height\":\"280px\"},\"title\":\"图文列表\",\"title_url\":\"\"}}}]}]},{\"type\":\"Layout\",\"id\":\"Layout-17121255471584\",\"props\":{\"layout_setting\":{\"style\":{\"boxSizing\":\"border-box\",\"marginBottom\":\"20px\",\"marginLeft\":\"auto\",\"marginRight\":\"auto\",\"marginTop\":\"16px\",\"maxWidth\":\"1858px\",\"paddingLeft\":\"32px\",\"paddingRight\":\"32px\"}}},\"children\":[{\"type\":\"BlockContainer\",\"id\":\"BlockContainer-17121255471585\",\"props\":{},\"children\":[{\"type\":\"BlockArticleList\",\"id\":\"10066\",\"props\":{\"block_props\":{\"block_id\":\"10066\",\"status\":0,\"template_config\":{\"display_content\":[0],\"display_mode\":0}},\"editor_props\":{\"show_header\":true,\"style\":{\"height\":\"280px\"},\"title\":\"图文列表\",\"title_url\":\"\"}}}]}]},{\"type\":\"Layout\",\"id\":\"Layout-17121255489376\",\"props\":{\"layout_setting\":{\"style\":{\"boxSizing\":\"border-box\",\"marginBottom\":\"20px\",\"marginLeft\":\"auto\",\"marginRight\":\"auto\",\"marginTop\":\"16px\",\"maxWidth\":\"1858px\",\"paddingLeft\":\"32px\",\"paddingRight\":\"32px\"}}},\"children\":[{\"type\":\"BlockContainer\",\"id\":\"BlockContainer-17121255489377\",\"props\":{},\"children\":[{\"type\":\"BlockDbsheetChart\",\"id\":\"10067\",\"props\":{\"block_props\":{\"block_id\":\"10067\",\"status\":0},\"editor_props\":{\"show_header\":true,\"style\":{\"height\":\"280px\"},\"title\":\"多维表仪表盘\",\"title_url\":\"\"}}}]}]},{\"type\":\"Layout\",\"id\":\"Layout-17121255496808\",\"props\":{\"layout_setting\":{\"style\":{\"boxSizing\":\"border-box\",\"marginBottom\":\"20px\",\"marginLeft\":\"auto\",\"marginRight\":\"auto\",\"marginTop\":\"16px\",\"maxWidth\":\"1858px\",\"paddingLeft\":\"32px\",\"paddingRight\":\"32px\"}}},\"children\":[{\"type\":\"BlockContainer\",\"id\":\"BlockContainer-17121255496809\",\"props\":{},\"children\":[{\"type\":\"BlockArticleList\",\"id\":\"10068\",\"props\":{\"block_props\":{\"block_id\":\"10068\",\"status\":0,\"template_config\":{\"display_content\":[0],\"display_mode\":0}},\"editor_props\":{\"show_header\":true,\"style\":{\"height\":\"280px\"},\"title\":\"图文列表\",\"title_url\":\"\"}}}]}]},{\"type\":\"Layout\",\"id\":\"Layout-171212555091910\",\"props\":{\"layout_setting\":{\"style\":{\"boxSizing\":\"border-box\",\"marginBottom\":\"20px\",\"marginLeft\":\"auto\",\"marginRight\":\"auto\",\"marginTop\":\"16px\",\"maxWidth\":\"1858px\",\"paddingLeft\":\"32px\",\"paddingRight\":\"32px\"}}},\"children\":[{\"type\":\"BlockContainer\",\"id\":\"BlockContainer-171212555091911\",\"props\":{},\"children\":[{\"type\":\"BlockArticleList\",\"id\":\"10069\",\"props\":{\"block_props\":{\"block_id\":\"10069\",\"status\":0,\"template_config\":{\"display_content\":[0],\"display_mode\":0}},\"editor_props\":{\"show_header\":true,\"style\":{\"height\":\"280px\"},\"title\":\"图文列表\",\"title_url\":\"\"}}}]}]},{\"type\":\"Layout\",\"id\":\"Layout-171212555192412\",\"props\":{\"layout_setting\":{\"style\":{\"boxSizing\":\"border-box\",\"marginBottom\":\"20px\",\"marginLeft\":\"auto\",\"marginRight\":\"auto\",\"marginTop\":\"16px\",\"maxWidth\":\"1858px\",\"paddingLeft\":\"32px\",\"paddingRight\":\"32px\"}}},\"children\":[{\"type\":\"BlockContainer\",\"id\":\"BlockContainer-171212555192413\",\"props\":{},\"children\":[{\"type\":\"BlockDbsheetChart\",\"id\":\"10070\",\"props\":{\"block_props\":{\"block_id\":\"10070\",\"status\":0},\"editor_props\":{\"show_header\":true,\"style\":{\"height\":\"280px\"},\"title\":\"多维表仪表盘\",\"title_url\":\"\"}}}]}]},{\"type\":\"Layout\",\"id\":\"Layout-171212555314814\",\"props\":{\"layout_setting\":{\"style\":{\"boxSizing\":\"border-box\",\"marginBottom\":\"20px\",\"marginLeft\":\"auto\",\"marginRight\":\"auto\",\"marginTop\":\"16px\",\"maxWidth\":\"1858px\",\"paddingLeft\":\"32px\",\"paddingRight\":\"32px\"}}},\"children\":[{\"type\":\"BlockContainer\",\"id\":\"BlockContainer-171212555314815\",\"props\":{},\"children\":[{\"type\":\"BlockWorkflow\",\"id\":\"10071\",\"props\":{\"block_props\":{\"block_id\":\"10071\",\"status\":0},\"editor_props\":{\"show_header\":true,\"style\":{\"height\":\"280px\"},\"title\":\"轻审批\",\"title_url\":\"\"}}}]}]},{\"type\":\"Layout\",\"id\":\"Layout-171212555363716\",\"props\":{\"layout_setting\":{\"style\":{\"boxSizing\":\"border-box\",\"marginBottom\":\"20px\",\"marginLeft\":\"auto\",\"marginRight\":\"auto\",\"marginTop\":\"16px\",\"maxWidth\":\"1858px\",\"paddingLeft\":\"32px\",\"paddingRight\":\"32px\"}}},\"children\":[{\"type\":\"BlockContainer\",\"id\":\"BlockContainer-171212555363717\",\"props\":{},\"children\":[{\"type\":\"BlockAnnouncement\",\"id\":\"10072\",\"props\":{\"block_props\":{\"block_id\":\"10072\",\"status\":2,\"template_config\":{\"display_mode\":1}},\"editor_props\":{\"show_header\":true,\"style\":{\"height\":\"280px\"},\"title\":\"公告\",\"title_url\":\"\"}}}]}]},{\"type\":\"Layout\",\"id\":\"Layout-171212555400318\",\"props\":{\"layout_setting\":{\"style\":{\"boxSizing\":\"border-box\",\"marginBottom\":\"20px\",\"marginLeft\":\"auto\",\"marginRight\":\"auto\",\"marginTop\":\"16px\",\"maxWidth\":\"1858px\",\"paddingLeft\":\"32px\",\"paddingRight\":\"32px\"}}},\"children\":[{\"type\":\"BlockContainer\",\"id\":\"BlockContainer-171212555400319\",\"props\":{},\"children\":[{\"type\":\"BlockTodo\",\"id\":\"10073\",\"props\":{\"block_props\":{\"block_id\":\"10073\",\"status\":0},\"editor_props\":{\"show_header\":true,\"style\":{\"height\":\"280px\"},\"title\":\"待办\",\"title_url\":\"\"}}}]}]},{\"type\":\"Layout\",\"id\":\"Layout-17249884978004\",\"props\":{\"layout_setting\":{\"style\":{\"boxSizing\":\"border-box\",\"marginBottom\":\"16px\",\"marginLeft\":\"auto\",\"marginRight\":\"auto\",\"marginTop\":\"16px\",\"maxWidth\":\"1858px\",\"paddingLeft\":\"32px\",\"paddingRight\":\"32px\"}}},\"children\":[{\"type\":\"BlockContainer\",\"id\":\"BlockContainer-17249884978005\",\"props\":{},\"children\":[{\"type\":\"blk_264eeb5d29f3173d953d8e806813fda0\",\"id\":\"18474\",\"props\":{\"block_props\":{\"block_id\":\"18474\",\"setting_url\":\"http://www.baidu.com\",\"status\":0},\"editor_props\":{\"show_header\":true,\"style\":{\"height\":\"280px\"},\"title\":\"测试噢\"}}}]}]},{\"type\":\"Layout\",\"id\":\"Layout-17249885109476\",\"props\":{\"layout_setting\":{\"style\":{\"boxSizing\":\"border-box\",\"marginBottom\":\"16px\",\"marginLeft\":\"auto\",\"marginRight\":\"auto\",\"marginTop\":\"16px\",\"maxWidth\":\"1858px\",\"paddingLeft\":\"32px\",\"paddingRight\":\"32px\"}}},\"children\":[{\"type\":\"BlockContainer\",\"id\":\"BlockContainer-17249885109477\",\"props\":{},\"children\":[{\"type\":\"BlockBanner\",\"id\":\"18475\",\"props\":{\"block_props\":{\"block_id\":\"18475\"},\"editor_props\":{\"show_header\":true,\"style\":{\"height\":\"280px\"},\"title\":\"宣传栏\"}}}]}]},{\"type\":\"Layout\",\"id\":\"Layout-17272556092674\",\"props\":{\"layout_setting\":{\"style\":{\"boxSizing\":\"border-box\",\"marginBottom\":\"16px\",\"marginLeft\":\"auto\",\"marginRight\":\"auto\",\"marginTop\":\"16px\",\"maxWidth\":\"1858px\",\"paddingLeft\":\"32px\",\"paddingRight\":\"32px\"}}},\"children\":[{\"type\":\"BlockContainer\",\"id\":\"BlockContainer-17272556092675\",\"props\":{},\"children\":[{\"type\":\"BlockAppList\",\"id\":\"19475\",\"props\":{\"block_props\":{\"block_id\":\"19475\",\"setting_url\":\"$entry(woa-open)$/workspace/app-list/19475\",\"status\":0},\"editor_props\":{\"show_header\":true,\"style\":{\"height\":\"280px\"},\"title\":\"应用列表\",\"title_url\":\"\"}}}]}]},{\"type\":\"Layout\",\"id\":\"Layout-17272556115066\",\"props\":{\"layout_setting\":{\"style\":{\"boxSizing\":\"border-box\",\"marginBottom\":\"16px\",\"marginLeft\":\"auto\",\"marginRight\":\"auto\",\"marginTop\":\"16px\",\"maxWidth\":\"1858px\",\"paddingLeft\":\"32px\",\"paddingRight\":\"32px\"}}},\"children\":[{\"type\":\"BlockContainer\",\"id\":\"BlockContainer-17272556115067\",\"props\":{},\"children\":[{\"type\":\"BlockRili\",\"id\":\"19476\",\"props\":{\"block_props\":{\"block_id\":\"19476\",\"status\":0},\"editor_props\":{\"show_header\":true,\"style\":{\"height\":\"280px\"},\"title\":\"日历\",\"title_url\":\"\"}}}]}]},{\"type\":\"Layout\",\"id\":\"Layout-17272556122398\",\"props\":{\"layout_setting\":{\"style\":{\"boxSizing\":\"border-box\",\"marginBottom\":\"16px\",\"marginLeft\":\"auto\",\"marginRight\":\"auto\",\"marginTop\":\"16px\",\"maxWidth\":\"1858px\",\"paddingLeft\":\"32px\",\"paddingRight\":\"32px\"}}},\"children\":[{\"type\":\"BlockContainer\",\"id\":\"BlockContainer-17272556122399\",\"props\":{},\"children\":[{\"type\":\"BlockWorkflow\",\"id\":\"19477\",\"props\":{\"block_props\":{\"block_id\":\"19477\",\"status\":0},\"editor_props\":{\"show_header\":true,\"style\":{\"height\":\"280px\"},\"title\":\"轻审批\",\"title_url\":\"\"}}}]}]},{\"type\":\"Layout\",\"id\":\"Layout-172725561268210\",\"props\":{\"layout_setting\":{\"style\":{\"boxSizing\":\"border-box\",\"marginBottom\":\"16px\",\"marginLeft\":\"auto\",\"marginRight\":\"auto\",\"marginTop\":\"16px\",\"maxWidth\":\"1858px\",\"paddingLeft\":\"32px\",\"paddingRight\":\"32px\"}}},\"children\":[{\"type\":\"BlockContainer\",\"id\":\"BlockContainer-172725561268211\",\"props\":{},\"children\":[{\"type\":\"BlockAnnouncement\",\"id\":\"19478\",\"props\":{\"block_props\":{\"block_id\":\"19478\",\"status\":2,\"template_config\":{\"display_mode\":1}},\"editor_props\":{\"show_header\":true,\"style\":{\"height\":\"280px\"},\"title\":\"公告\",\"title_url\":\"\"}}}]}]},{\"type\":\"Layout\",\"id\":\"Layout-172725561377912\",\"props\":{\"layout_setting\":{\"style\":{\"boxSizing\":\"border-box\",\"marginBottom\":\"16px\",\"marginLeft\":\"auto\",\"marginRight\":\"auto\",\"marginTop\":\"16px\",\"maxWidth\":\"1858px\",\"paddingLeft\":\"32px\",\"paddingRight\":\"32px\"}}},\"children\":[{\"type\":\"BlockContainer\",\"id\":\"BlockContainer-172725561377913\",\"props\":{},\"children\":[{\"type\":\"BlockArticleList\",\"id\":\"19479\",\"props\":{\"block_props\":{\"block_id\":\"19479\",\"setting_url\":\"$entry(woa-open)$/workspace/article-list/19479\",\"status\":0,\"template_config\":{\"display_content\":[0],\"display_mode\":0}},\"editor_props\":{\"show_header\":true,\"style\":{\"height\":\"280px\"},\"title\":\"图文列表\",\"title_url\":\"\"}}}]}]},{\"type\":\"Layout\",\"id\":\"Layout-172725561421914\",\"props\":{\"layout_setting\":{\"style\":{\"boxSizing\":\"border-box\",\"marginBottom\":\"16px\",\"marginLeft\":\"auto\",\"marginRight\":\"auto\",\"marginTop\":\"16px\",\"maxWidth\":\"1858px\",\"paddingLeft\":\"32px\",\"paddingRight\":\"32px\"}}},\"children\":[{\"type\":\"BlockContainer\",\"id\":\"BlockContainer-172725561421915\",\"props\":{},\"children\":[{\"type\":\"BlockCompanyDigitalAsset\",\"id\":\"19480\",\"props\":{\"block_props\":{\"block_id\":\"19480\",\"status\":0},\"editor_props\":{\"show_header\":true,\"style\":{\"height\":\"280px\"},\"title\":\"数字资产\",\"title_url\":\"\"}}}]}]},{\"type\":\"Layout\",\"id\":\"Layout-172725561456916\",\"props\":{\"layout_setting\":{\"style\":{\"boxSizing\":\"border-box\",\"marginBottom\":\"16px\",\"marginLeft\":\"auto\",\"marginRight\":\"auto\",\"marginTop\":\"16px\",\"maxWidth\":\"1858px\",\"paddingLeft\":\"32px\",\"paddingRight\":\"32px\"}}},\"children\":[{\"type\":\"BlockContainer\",\"id\":\"BlockContainer-172725561456917\",\"props\":{},\"children\":[{\"type\":\"BlockPersonalPrepareLessons\",\"id\":\"19481\",\"props\":{\"block_props\":{\"block_id\":\"19481\",\"status\":0},\"editor_props\":{\"show_header\":true,\"style\":{\"height\":\"280px\"},\"title\":\"我的备课本\",\"title_url\":\"\"}}}]}]},{\"type\":\"Layout\",\"id\":\"Layout-172725561492918\",\"props\":{\"layout_setting\":{\"style\":{\"boxSizing\":\"border-box\",\"marginBottom\":\"16px\",\"marginLeft\":\"auto\",\"marginRight\":\"auto\",\"marginTop\":\"16px\",\"maxWidth\":\"1858px\",\"paddingLeft\":\"32px\",\"paddingRight\":\"32px\"}}},\"children\":[{\"type\":\"BlockContainer\",\"id\":\"BlockContainer-172725561492919\",\"props\":{},\"children\":[{\"type\":\"BlockGroupPrepareLessons\",\"id\":\"19482\",\"props\":{\"block_props\":{\"block_id\":\"19482\",\"status\":0},\"editor_props\":{\"show_header\":true,\"style\":{\"height\":\"280px\"},\"title\":\"协同教研\",\"title_url\":\"\"}}}]}]}]}"
	//content = "{\"type\":\"Root\",\"id\":\"root\",\"props\":{},\"children\":[{\"type\":\"BlockPCHeader\",\"id\":\"BlockPCHeader_1\",\"props\":{\"header_props\":{\"all_buttons\":[{\"enable\":true,\"key\":\"allApp\",\"name\":\"所有应用\",\"pc_open_mode\":1,\"url\":\"\"},{\"enable\":true,\"key\":\"createApp\",\"name\":\"应用开发\",\"pc_open_mode\":1,\"url\":\"\"},{\"enable\":true,\"key\":\"manageApp\",\"name\":\"应用管理\",\"pc_open_mode\":1,\"url\":\"\"},{\"enable\":true,\"key\":\"groupSetting\",\"name\":\"设置\",\"pc_open_mode\":1,\"url\":\"\"},{\"enable\":false,\"key\":\"getApps\",\"name\":\"获取应用\",\"pc_open_mode\":2,\"url\":\"\"},{\"enable\":false,\"key\":\"customApp\",\"name\":\"搭建应用\",\"pc_open_mode\":2,\"url\":\"\"}],\"buttons\":[{\"key\":\"allApp\",\"name\":\"所有应用\",\"pc_open_mode\":1,\"url\":\"\"},{\"key\":\"createApp\",\"name\":\"应用开发\",\"pc_open_mode\":1,\"url\":\"\"},{\"key\":\"manageApp\",\"name\":\"应用管理\",\"pc_open_mode\":1,\"url\":\"\"},{\"key\":\"groupSetting\",\"name\":\"设置\",\"pc_open_mode\":1,\"url\":\"\"}]}}},{\"type\":\"Layout\",\"id\":\"Layout-17115471592394\",\"props\":{\"layout_setting\":{\"style\":{\"boxSizing\":\"border-box\",\"marginBottom\":\"20px\",\"marginLeft\":\"auto\",\"marginRight\":\"auto\",\"marginTop\":\"16px\",\"maxWidth\":\"1858px\",\"paddingLeft\":\"32px\",\"paddingRight\":\"32px\"}}},\"children\":[{\"type\":\"BlockContainer\",\"id\":\"BlockContainer-17115471592395\",\"props\":{},\"children\":[{\"type\":\"BlockAppListFluid\",\"id\":\"9563\",\"props\":{\"block_props\":{\"block_id\":\"9563\",\"status\":0},\"editor_props\":{\"show_header\":true,\"style\":{\"height\":\"auto\"},\"title\":\"系统应用列表\",\"title_url\":\"\"}}}]}]},{\"type\":\"Layout\",\"id\":\"Layout-17115472300156\",\"props\":{\"layout_setting\":{\"style\":{\"boxSizing\":\"border-box\",\"marginBottom\":\"20px\",\"marginLeft\":\"auto\",\"marginRight\":\"auto\",\"marginTop\":\"16px\",\"maxWidth\":\"1858px\",\"paddingLeft\":\"32px\",\"paddingRight\":\"32px\"}}},\"children\":[{\"type\":\"BlockContainer\",\"id\":\"BlockContainer-17115472300157\",\"props\":{},\"children\":[{\"type\":\"BlockArticleList\",\"id\":\"9564\",\"props\":{\"block_props\":{\"block_id\":\"9564\",\"status\":0,\"template_config\":{\"display_content\":[0],\"display_mode\":0}},\"editor_props\":{\"show_header\":true,\"style\":{\"height\":\"280px\"},\"title\":\"图文列表\",\"title_url\":\"\"}}}]}]}]}"
	content  = "{\"type\":\"Root\",\"id\":\"root\",\"props\":{},\"children\":[{\"type\":\"BlockPCHeader\",\"id\":\"BlockPCHeader\",\"props\":{}}]}"
	content2 = `{"type":"Root","id":"root","props":{},"children":[{"type":"BlockPCHeader","id":"BlockPCHeader","props":{"header_props":{"all_buttons":[{"enable":true,"key":"allApp","name":"所有应用","pc_open_mode":1,"url":""},{"enable":true,"key":"createApp","name":"应用开发","pc_open_mode":1,"url":""},{"enable":true,"key":"manageApp","name":"应用管理","pc_open_mode":1,"url":""},{"enable":true,"key":"getApps","name":"获取应用","pc_open_mode":2,"url":""},{"enable":true,"key":"customApp","name":"搭建应用","pc_open_mode":2,"url":""},{"enable":true,"key":"groupSetting","name":"设置","pc_open_mode":1,"url":""},{"enable":false,"key":"1729662636833","name":"嘿嘿vnbcscdd","pc_open_mode":1,"url":"http://baidu.com"},{"enable":false,"key":"1730280509901000000","name":"cscxql","pc_open_mode":1,"url":"http://baidu.om"},{"enable":false,"key":"1730281061390000000","name":"https://op","pc_open_mode":1,"url":"https://open-xz.wps.cn/workspace/builder/9042"},{"enable":false,"key":"1730283435529000000","name":"https://op","pc_open_mode":1,"url":"https://open-xz.wps.cn/workspace/builder/9290"},{"key":"1730284734296000000","name":" zxx ","url":"https://open-xz.wps.cn/workspace/builder/9077","enable":false,"pc_open_mode":1}],"buttons":[{"enable":true,"key":"allApp","name":"所有应用","pc_open_mode":1,"url":""},{"enable":true,"key":"createApp","name":"应用开发","pc_open_mode":1,"url":""},{"enable":true,"key":"manageApp","name":"应用管理","pc_open_mode":1,"url":""},{"enable":true,"key":"getApps","name":"获取应用","pc_open_mode":2,"url":""},{"enable":true,"key":"customApp","name":"搭建应用","pc_open_mode":2,"url":""},{"enable":true,"key":"groupSetting","name":"设置","pc_open_mode":1,"url":""}]}}},{"type":"Layout","id":"Layout-17290808682084","props":{"layout_setting":{"style":{"boxSizing":"border-box","marginBottom":"16px","marginLeft":"auto","marginRight":"auto","marginTop":"16px","maxWidth":"1858px","paddingLeft":"32px","paddingRight":"32px"}}},"children":[{"type":"BlockContainer","id":"BlockContainer-17290808682085","props":{},"children":[{"type":"BlockTodo","id":"20963","props":{"block_props":{"block_id":"20963","status":0,"template_config":{"display_content":[0,1]}},"editor_props":{"show_header":true,"style":{"height":"280px"},"title":"vdv","title_url":""}}}]}]},{"type":"Layout","id":"Layout-17294995274894","props":{"layout_setting":{"style":{"boxSizing":"border-box","marginBottom":"16px","marginLeft":"auto","marginRight":"auto","marginTop":"16px","maxWidth":"1858px","paddingLeft":"32px","paddingRight":"32px"}}},"children":[{"type":"BlockContainer","id":"BlockContainer-17294995274895","props":{},"children":[{"type":"BlockFavoriteApp","id":"22040","props":{"block_props":{"block_id":"22040","status":0,"template_config":{"display_mode":"all","single_count_mode":"resize"}},"editor_props":{"show_header":true,"style":{"height":"280px"},"title":"常用应用"}}}]}]},{"type":"Layout","id":"Layout-17302555370244","props":{"layout_setting":{"style":{"boxSizing":"border-box","marginBottom":"16px","marginLeft":"auto","marginRight":"auto","marginTop":"16px","maxWidth":"1858px","paddingLeft":"32px","paddingRight":"32px"}}},"children":[{"type":"BlockContainer","id":"BlockContainer-17302555370245","props":{},"children":[{"type":"BlockBanner","id":"22033","props":{"block_props":{"block_id":"22033","setting_url":"https://open-xz.wps.cn/workspace/banner/22033?client=pc&config=%7B%22maxWidth%22%3A1794%2C%22minWidth%22%3A704%2C%22height%22%3A280%7D"},"editor_props":{"show_header":true,"style":{"height":"280px"},"title":"宣传栏"}}}]}]},{"type":"Layout","id":"Layout-17302555513966","props":{"layout_setting":{"style":{"boxSizing":"border-box","marginBottom":"16px","marginLeft":"auto","marginRight":"auto","marginTop":"16px","maxWidth":"1858px","paddingLeft":"32px","paddingRight":"32px"}}},"children":[{"type":"BlockContainer","id":"BlockContainer-17302555513967","props":{},"children":[{"type":"BlockAppList","id":"22034","props":{"block_props":{"block_id":"22034","setting_url":"https://open-xz.wps.cn/workspace/app-list/22034","status":0},"editor_props":{"show_header":true,"style":{"height":"280px"},"title":"应用列表","title_url":""}}}]}]},{"type":"Layout","id":"Layout-17302558277288","props":{"layout_setting":{"style":{"boxSizing":"border-box","marginBottom":"16px","marginLeft":"auto","marginRight":"auto","marginTop":"16px","maxWidth":"1858px","paddingLeft":"32px","paddingRight":"32px"}}},"children":[{"type":"BlockContainer","id":"BlockContainer-17302558277289","props":{},"children":[{"type":"BlockRili","id":"22035","props":{"block_props":{"block_id":"22035","status":0},"editor_props":{"show_header":true,"style":{"height":"280px"},"title":"日历","title_url":""}}}]}]},{"type":"Layout","id":"Layout-173025583179210","props":{"layout_setting":{"style":{"boxSizing":"border-box","marginBottom":"16px","marginLeft":"auto","marginRight":"auto","marginTop":"16px","maxWidth":"1858px","paddingLeft":"32px","paddingRight":"32px"}}},"children":[{"type":"BlockContainer","id":"BlockContainer-173025583179211","props":{},"children":[{"type":"BlockAnnouncement","id":"22036","props":{"block_props":{"block_id":"22036","status":0,"template_config":{"display_mode":1}},"editor_props":{"show_header":true,"style":{"height":"280px"},"title":"公告","title_url":""}}}]}]},{"type":"Layout","id":"Layout-173025583507912","props":{"layout_setting":{"style":{"boxSizing":"border-box","marginBottom":"16px","marginLeft":"auto","marginRight":"auto","marginTop":"16px","maxWidth":"1858px","paddingLeft":"32px","paddingRight":"32px"}}},"children":[{"type":"BlockContainer","id":"BlockContainer-173025583507913","props":{},"children":[{"type":"BlockBasicApp","id":"22044","props":{"block_props":{"block_id":"22044","status":0,"template_config":{"display_mode":"all","single_count_mode":"resize"}},"editor_props":{"show_header":true,"style":{"height":"280px"},"title":"基础应用"}}}]}]},{"type":"Layout","id":"Layout-173025583909014","props":{"layout_setting":{"style":{"boxSizing":"border-box","marginBottom":"16px","marginLeft":"auto","marginRight":"auto","marginTop":"16px","maxWidth":"1858px","paddingLeft":"32px","paddingRight":"32px"}}},"children":[{"type":"BlockContainer","id":"BlockContainer-173025583909015","props":{},"children":[{"type":"BlockWorkflow","id":"22038","props":{"block_props":{"block_id":"22038","status":0},"editor_props":{"show_header":true,"style":{"height":"280px"},"title":"轻审批","title_url":""}}}]}]},{"type":"Layout","id":"Layout-173025584708216","props":{"layout_setting":{"style":{"boxSizing":"border-box","marginBottom":"16px","marginLeft":"auto","marginRight":"auto","marginTop":"16px","maxWidth":"1858px","paddingLeft":"32px","paddingRight":"32px"}}},"children":[{"type":"BlockContainer","id":"BlockContainer-173025584708217","props":{},"children":[{"type":"BlockAppList","id":"22041","props":{"block_props":{"block_id":"22041","setting_url":"https://open-xz.wps.cn/workspace/app-list/22041","status":0},"editor_props":{"show_header":true,"style":{"height":"280px"},"title":"应用列表","title_url":""}}}]}]},{"type":"Layout","id":"Layout-173025609661318","props":{"layout_setting":{"style":{"boxSizing":"border-box","marginBottom":"16px","marginLeft":"auto","marginRight":"auto","marginTop":"16px","maxWidth":"1858px","paddingLeft":"32px","paddingRight":"32px"}}},"children":[{"type":"BlockContainer","id":"BlockContainer-173025609661319","props":{},"children":[{"type":"BlockRili","id":"22042","props":{"block_props":{"block_id":"22042","status":0},"editor_props":{"show_header":true,"style":{"height":"280px"},"title":"日历","title_url":""}}}]}]},{"type":"Layout","id":"Layout-173025610815020","props":{"layout_setting":{"style":{"boxSizing":"border-box","marginBottom":"16px","marginLeft":"auto","marginRight":"auto","marginTop":"16px","maxWidth":"1858px","paddingLeft":"32px","paddingRight":"32px"}}},"children":[{"type":"BlockContainer","id":"BlockContainer-173025610815021","props":{},"children":[{"type":"BlockAnnouncement","id":"22043","props":{"block_props":{"block_id":"22043","status":0,"template_config":{"display_mode":1}},"editor_props":{"show_header":true,"style":{"height":"280px"},"title":"公告","title_url":""}}}]}]},{"type":"Layout","id":"Layout-173025613287022","props":{"layout_setting":{"style":{"boxSizing":"border-box","marginBottom":"16px","marginLeft":"auto","marginRight":"auto","marginTop":"16px","maxWidth":"1858px","paddingLeft":"32px","paddingRight":"32px"}}},"children":[{"type":"BlockContainer","id":"BlockContainer-173025613287123","props":{},"children":[{"type":"BlockAppListFluid","id":"22045","props":{"block_props":{"block_id":"22045","status":0},"editor_props":{"show_header":true,"style":{"height":"auto"},"title":"系统应用列表","title_url":""}}}]}]},{"type":"Layout","id":"Layout-173025614290524","props":{"layout_setting":{"style":{"boxSizing":"border-box","marginBottom":"16px","marginLeft":"auto","marginRight":"auto","marginTop":"16px","maxWidth":"1858px","paddingLeft":"32px","paddingRight":"32px"}}},"children":[{"type":"BlockContainer","id":"BlockContainer-173025614290525","props":{},"children":[{"type":"BlockWorkflow","id":"22046","props":{"block_props":{"block_id":"22046","status":0},"editor_props":{"show_header":true,"style":{"height":"280px"},"title":"轻审批","title_url":""}}}]}]},{"type":"Layout","id":"Layout-173025615190426","props":{"layout_setting":{"style":{"boxSizing":"border-box","marginBottom":"16px","marginLeft":"auto","marginRight":"auto","marginTop":"16px","maxWidth":"1858px","paddingLeft":"32px","paddingRight":"32px"}}},"children":[{"type":"BlockContainer","id":"BlockContainer-173025615190427","props":{},"children":[{"type":"BlockTodo","id":"22047","props":{"block_props":{"block_id":"22047","status":0,"template_config":{"display_content":[0,1]}},"editor_props":{"show_header":true,"style":{"height":"280px"},"title":"待办","title_url":""}}}]}]},{"type":"Layout","id":"Layout-173025616087728","props":{"layout_setting":{"style":{"boxSizing":"border-box","marginBottom":"16px","marginLeft":"auto","marginRight":"auto","marginTop":"16px","maxWidth":"1858px","paddingLeft":"32px","paddingRight":"32px"}}},"children":[{"type":"BlockContainer","id":"BlockContainer-173025616087729","props":{},"children":[{"type":"BlockDbsheetChart","id":"22048","props":{"block_props":{"block_id":"22048","setting_url":"https://open-xz.wps.cn/workspace/db-sheet/22048","status":0},"editor_props":{"show_header":true,"style":{"height":"280px"},"title":"多维表仪表盘","title_url":""}}}]}]},{"type":"Layout","id":"Layout-173025617757130","props":{"layout_setting":{"style":{"boxSizing":"border-box","marginBottom":"16px","marginLeft":"auto","marginRight":"auto","marginTop":"16px","maxWidth":"1858px","paddingLeft":"32px","paddingRight":"32px"}}},"children":[{"type":"BlockContainer","id":"BlockContainer-173025617757131","props":{}}]}]}`
)

func Test_Service_overWriteI18nData(t *testing.T) {
	Convey("Test_Service_overWriteI18nData success", t, func() {
		customStub.GetContentByRecordIdsAndLangCode(map[int64]map[i18n_mod.I18nKey]string{
			9563: {
				"title":          "替换文本吗",
				"name_createApp": "替换文本吗",
			},
			1: {
				"name_allApp":    "测试",
				"name_createApp": "测试",
			},
		}, nil)
		got, err := s.overWriteI18nData(kcontexts.WithLang(ctx, string(i18n_mod.I18nLangCodeZhCn)), workbenchId, content)
		So(err, ShouldBeNil)
		So(len(got), ShouldNotEqual, 0)
		customStub.CustomPatchReset()
	})
}

func TestService_getBlockTypeIdFromWorkbenchContent(t *testing.T) {
	type fields struct {
		workbenchDao                     repo.CustomWorkbenchDao
		workbenchBlockDao                repo.WorkbenchBlockDao
		identity                         *rpc.IdentityRepoImpl
		setting                          *rpc.WorkspaceSettingRepoImpl
		app                              repo.AppRepo
		oss                              repo.OssRepo
		dbSheet                          *udmProxy.DbsheetProxy
		wpsPlus                          wpsplus.DcmAPI
		edu                              repo.EduRepo
		cache                            *customWorkbenchCache
		encryptor                        encryption.Encryption
		appConfigService                 repo.AppConfigRepo
		appMessageService                repo.AppMessageRepo
		regexOfflineVersion              *regexp.Regexp
		objectStoreService               repo.ObjectStoreRepo
		grpcWorkbenchBlockLogicServiceV3 repo.WorkbenchLogicRepo
		openPlatform365Proxy             *udmProxy.OpenPlatform365Proxy
	}
	type args struct {
		ctx     context.Context
		content string
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		want    *workbench_mod.BlockEndPoint
		want1   []workbench_mod.BlockTemplateType
		want2   []*workbench_mod.BlockEndPoint
		wantErr bool
	}{
		// TODO: Add test cases.
		{
			name: "",
			args: args{
				ctx:     context.Background(),
				content: content2,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Service{
				workbenchDao:                     tt.fields.workbenchDao,
				workbenchBlockDao:                tt.fields.workbenchBlockDao,
				identity:                         tt.fields.identity,
				setting:                          tt.fields.setting,
				app:                              tt.fields.app,
				oss:                              tt.fields.oss,
				dbSheet:                          tt.fields.dbSheet,
				wpsPlus:                          tt.fields.wpsPlus,
				edu:                              tt.fields.edu,
				cache:                            tt.fields.cache,
				encryptor:                        tt.fields.encryptor,
				appConfigService:                 tt.fields.appConfigService,
				appMessageService:                tt.fields.appMessageService,
				regexOfflineVersion:              tt.fields.regexOfflineVersion,
				objectStoreService:               tt.fields.objectStoreService,
				grpcWorkbenchBlockLogicServiceV3: tt.fields.grpcWorkbenchBlockLogicServiceV3,
				openPlatform365Proxy:             tt.fields.openPlatform365Proxy,
			}
			got, got1, got2, err := s.getBlockTypeIdFromWorkbenchContent(tt.args.ctx, tt.args.content)
			if (err != nil) != tt.wantErr {
				t.Errorf("getBlockTypeIdFromWorkbenchContent() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			src, _ := json.Marshal(got)
			if len(src) == 0 || got == nil || len(got1) == 0 || len(got2) == 0 {
				t.Errorf("invalid")
				return
			}
		})
	}
}

func TestService_GetCustomWorkbenchContent_FirstVisitInit(t *testing.T) {
	Convey("user workbench with no content should return default content without creating draft/formal", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{}}

		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GetCustomWorkbenchByIDWithI18n",
			func(_ *Service, _ context.Context, _ int64) (*workbench_mod.DaoWorkbench, error) {
				return &workbench_mod.DaoWorkbench{Id: 1001, WorkbenchId: 1001, Status: workbench_mod.WorkbenchStatusActive, WorkbenchDimension: workbench_mod.WorkbenchDimensionUser}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64) (*workbench_mod.DaoWorkbench, error) {
				return &workbench_mod.DaoWorkbench{Id: 1001, WorkbenchId: 1001, Status: workbench_mod.WorkbenchStatusActive, WorkbenchDimension: workbench_mod.WorkbenchDimensionUser}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "IsWorkbenchVisible",
			func(_ *Service, _ context.Context, _ *workbench_mod.DaoWorkbench, _ *pkg.Device) bool { return true })
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchVisit",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64, _ int64) (*workbench_mod.DaoWorkbenchVisit, error) {
				return nil, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "CreateCustomWorkbenchVisit",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ *workbench_mod.DaoWorkbenchVisit) (int64, error) {
				return 1, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getPlatform",
			func(_ *Service, _ context.Context, _ []string, _ string) (workbench_mod.Platform, bool) {
				return workbench_mod.PlatformPC, true
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GetBlockPackages",
			func(_ *Service, _ context.Context, pcContent, mobileContent string, _ int64, _ map[workbench_mod.BlockStatus]struct{}, _ []workbench_mod.BlockVersionStatus, _ string, _ workbench_mod.Platform) (string, string, []*workbench_mod.BlockPackagesRespForWorkbench, error) {
				return pcContent, mobileContent, nil, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "overWriteI18nData",
			func(_ *Service, _ context.Context, _ int64, content string) (string, error) { return content, nil })

		createCnt := 0
		formalReady := false
		draftReady := false
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchContentByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64, isDraft workbench_mod.WorkbenchDraft) (*workbench_mod.DaoWorkbenchContent, error) {
				if isDraft == workbench_mod.WorkbenchDraftFalse {
					if !formalReady {
						return nil, model.ErrNoRows
					}
				}
				if isDraft == workbench_mod.WorkbenchDraftTrue {
					if !draftReady {
						return nil, model.ErrNoRows
					}
				}
				return &workbench_mod.DaoWorkbenchContent{WorkbenchId: 1001, PcContent: "{}", MobileContent: "{}", Utime: 123}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "CreateCustomWorkbenchContent",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64, isDraft workbench_mod.WorkbenchDraft, _, _, _ string) error {
				createCnt++
				if isDraft == workbench_mod.WorkbenchDraftFalse {
					formalReady = true
				}
				if isDraft == workbench_mod.WorkbenchDraftTrue {
					draftReady = true
				}
				return nil
			})

		resp, err := svc.GetCustomWorkbenchContent(context.Background(), 1, 1, 1001, &pkg.Device{AppVersion: "999.0.0"}, []string{"pc"}, "", "")
		So(err, ShouldBeNil)
		So(resp, ShouldNotBeNil)
		So(createCnt, ShouldEqual, 0)
		So(resp.Content, ShouldNotBeNil)
		So(resp.Content.IsInitialized, ShouldNotBeNil)
		So(*resp.Content.IsInitialized, ShouldBeFalse)
	})

	Convey("user workbench with existing content should skip create", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{}}

		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GetCustomWorkbenchByIDWithI18n",
			func(_ *Service, _ context.Context, _ int64) (*workbench_mod.DaoWorkbench, error) {
				return &workbench_mod.DaoWorkbench{Id: 1002, WorkbenchId: 1002, Status: workbench_mod.WorkbenchStatusActive, WorkbenchDimension: workbench_mod.WorkbenchDimensionUser}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64) (*workbench_mod.DaoWorkbench, error) {
				return &workbench_mod.DaoWorkbench{Id: 1002, WorkbenchId: 1002, Status: workbench_mod.WorkbenchStatusActive, WorkbenchDimension: workbench_mod.WorkbenchDimensionUser}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "IsWorkbenchVisible",
			func(_ *Service, _ context.Context, _ *workbench_mod.DaoWorkbench, _ *pkg.Device) bool { return true })
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchVisit",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64, _ int64) (*workbench_mod.DaoWorkbenchVisit, error) {
				return &workbench_mod.DaoWorkbenchVisit{Id: 1, UserId: 1, WorkbenchId: 1002}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getPlatform",
			func(_ *Service, _ context.Context, _ []string, _ string) (workbench_mod.Platform, bool) {
				return workbench_mod.PlatformPC, true
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GetBlockPackages",
			func(_ *Service, _ context.Context, pcContent, mobileContent string, _ int64, _ map[workbench_mod.BlockStatus]struct{}, _ []workbench_mod.BlockVersionStatus, _ string, _ workbench_mod.Platform) (string, string, []*workbench_mod.BlockPackagesRespForWorkbench, error) {
				return pcContent, mobileContent, nil, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "overWriteI18nData",
			func(_ *Service, _ context.Context, _ int64, content string) (string, error) { return content, nil })
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchContentByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64, _ workbench_mod.WorkbenchDraft) (*workbench_mod.DaoWorkbenchContent, error) {
				return &workbench_mod.DaoWorkbenchContent{WorkbenchId: 1002, PcContent: "{}", MobileContent: "{}", Utime: 456}, nil
			})

		createCnt := 0
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "CreateCustomWorkbenchContent",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64, _ workbench_mod.WorkbenchDraft, _, _, _ string) error {
				createCnt++
				return nil
			})

		resp, err := svc.GetCustomWorkbenchContent(context.Background(), 1, 1, 1002, &pkg.Device{AppVersion: "999.0.0"}, []string{"pc"}, "", "")
		So(err, ShouldBeNil)
		So(resp, ShouldNotBeNil)
		So(createCnt, ShouldEqual, 0)
		So(resp.Content, ShouldNotBeNil)
		So(resp.Content.IsInitialized, ShouldNotBeNil)
		So(*resp.Content.IsInitialized, ShouldBeTrue)
	})

	Convey("company workbench should not trigger user content init", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{}}

		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GetCustomWorkbenchByIDWithI18n",
			func(_ *Service, _ context.Context, _ int64) (*workbench_mod.DaoWorkbench, error) {
				return &workbench_mod.DaoWorkbench{Id: 1004, WorkbenchId: 1004, Status: workbench_mod.WorkbenchStatusActive, WorkbenchDimension: workbench_mod.WorkbenchDimensionCompany}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "IsWorkbenchVisible",
			func(_ *Service, _ context.Context, _ *workbench_mod.DaoWorkbench, _ *pkg.Device) bool { return true })
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchVisit",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64, _ int64) (*workbench_mod.DaoWorkbenchVisit, error) {
				return nil, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "CreateCustomWorkbenchVisit",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ *workbench_mod.DaoWorkbenchVisit) (int64, error) {
				return 4, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getPlatform",
			func(_ *Service, _ context.Context, _ []string, _ string) (workbench_mod.Platform, bool) {
				return workbench_mod.PlatformPC, true
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GetBlockPackages",
			func(_ *Service, _ context.Context, pcContent, mobileContent string, _ int64, _ map[workbench_mod.BlockStatus]struct{}, _ []workbench_mod.BlockVersionStatus, _ string, _ workbench_mod.Platform) (string, string, []*workbench_mod.BlockPackagesRespForWorkbench, error) {
				return pcContent, mobileContent, nil, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "overWriteI18nData",
			func(_ *Service, _ context.Context, _ int64, content string) (string, error) { return content, nil })
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchContentByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64, _ workbench_mod.WorkbenchDraft) (*workbench_mod.DaoWorkbenchContent, error) {
				return &workbench_mod.DaoWorkbenchContent{WorkbenchId: 1004, PcContent: "{}", MobileContent: "{}", Utime: 100}, nil
			})

		createCnt := 0
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "CreateCustomWorkbenchContent",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64, _ workbench_mod.WorkbenchDraft, _, _, _ string) error {
				createCnt++
				return nil
			})

		resp, err := svc.GetCustomWorkbenchContent(context.Background(), 1, 1, 1004, &pkg.Device{AppVersion: "999.0.0"}, []string{"pc"}, "", "")
		So(err, ShouldBeNil)
		So(resp, ShouldNotBeNil)
		So(createCnt, ShouldEqual, 0)
		So(resp.Content, ShouldNotBeNil)
		So(resp.Content.IsInitialized, ShouldBeNil)
	})
}

func TestService_calcWorkbenchIsNew(t *testing.T) {
	svc := &Service{}
	baseline := conf.DefaultCustomWorkbenchCutoffTimeline
	cases := []struct {
		name       string
		ctime      int64
		hasVisited bool
		want       bool
	}{
		{name: "visited should always be false", ctime: baseline + 1, hasVisited: true, want: false},
		{name: "invalid ctime should be false", ctime: 0, hasVisited: false, want: false},
		{name: "before baseline should be false", ctime: baseline - 1, hasVisited: false, want: false},
		{name: "at baseline should be true", ctime: baseline, hasVisited: false, want: true},
		{name: "after baseline should be true", ctime: baseline + 1, hasVisited: false, want: true},
	}
	for _, tc := range cases {
		got := svc.calcWorkbenchIsNew(tc.ctime, tc.hasVisited)
		if got != tc.want {
			t.Fatalf("%s: got=%v, want=%v", tc.name, got, tc.want)
		}
	}
}

func TestService_calcWorkbenchIsNewByBaseline_FromConfig(t *testing.T) {
	svc := &Service{}
	customStub.CustomPatchReset()
	defer customStub.CustomPatchReset()

	customStub.patches.ApplyFunc(conf.GetCustomWorkbenchCutoffTimeline, func(context.Context) int64 {
		return 1776009601
	})
	if svc.calcWorkbenchIsNewByBaseline(1776009600) {
		t.Fatalf("expected false when ctime is lower than config baseline")
	}
	if !svc.calcWorkbenchIsNewByBaseline(1776009601) {
		t.Fatalf("expected true when ctime equals config baseline")
	}

	customStub.CustomPatchReset()
	customStub.patches.ApplyFunc(conf.GetCustomWorkbenchCutoffTimeline, func(context.Context) int64 {
		return conf.DefaultCustomWorkbenchCutoffTimeline
	})
	if !svc.calcWorkbenchIsNewByBaseline(conf.DefaultCustomWorkbenchCutoffTimeline) {
		t.Fatalf("expected fallback baseline when config is invalid")
	}
}

func TestService_getVisitedWorkbenchSet(t *testing.T) {
	Convey("getVisitedWorkbenchSet should deduplicate/filter ids and mark visits", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
		}

		called := false
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchVisitsByUserAndWorkbenchIDs",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, userId int64, workbenchIds []int64) ([]*workbench_mod.DaoWorkbenchVisit, error) {
				called = true
				So(userId, ShouldEqual, int64(10))
				So(len(workbenchIds), ShouldEqual, 2)
				So(workbenchIds[0], ShouldEqual, int64(1))
				So(workbenchIds[1], ShouldEqual, int64(2))
				return []*workbench_mod.DaoWorkbenchVisit{
					{UserId: userId, WorkbenchId: 1},
					{UserId: userId, WorkbenchId: 2},
				}, nil
			})

		got, err := svc.getVisitedWorkbenchSet(context.Background(), 10, []int64{1, 1, 2, 0, -3})
		So(err, ShouldBeNil)
		So(called, ShouldBeTrue)
		So(got[1], ShouldBeTrue)
		So(got[2], ShouldBeTrue)
		So(len(got), ShouldEqual, 2)
	})

	Convey("getVisitedWorkbenchSet invalid user should return error", t, func() {
		svc := &Service{
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
		}
		_, err := svc.getVisitedWorkbenchSet(context.Background(), 0, []int64{1})
		So(err, ShouldNotBeNil)
	})
}

func TestService_CreateCustomWorkbenchVisit(t *testing.T) {
	Convey("existing visit should return existing id", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
		}

		createCalled := false
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchVisit",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, userId int64, workbenchId int64) (*workbench_mod.DaoWorkbenchVisit, error) {
				So(userId, ShouldEqual, int64(10))
				So(workbenchId, ShouldEqual, int64(1001))
				return &workbench_mod.DaoWorkbenchVisit{Id: 7, UserId: userId, WorkbenchId: workbenchId}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "CreateCustomWorkbenchVisit",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ *workbench_mod.DaoWorkbenchVisit) (int64, error) {
				createCalled = true
				return 0, nil
			})

		id, err := svc.CreateCustomWorkbenchVisit(context.Background(), 1001, 10, 41000207)
		So(err, ShouldBeNil)
		So(id, ShouldEqual, int64(7))
		So(createCalled, ShouldBeFalse)
	})

	Convey("duplicate insert should fallback to existing record", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
		}

		getCallCount := 0
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchVisit",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64, _ int64) (*workbench_mod.DaoWorkbenchVisit, error) {
				getCallCount++
				if getCallCount == 1 {
					return nil, nil
				}
				return &workbench_mod.DaoWorkbenchVisit{Id: 8, UserId: 10, WorkbenchId: 1001}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "CreateCustomWorkbenchVisit",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ *workbench_mod.DaoWorkbenchVisit) (int64, error) {
				return 0, model.ErrDBKeyDuplicate
			})

		id, err := svc.CreateCustomWorkbenchVisit(context.Background(), 1001, 10, 41000207)
		So(err, ShouldBeNil)
		So(id, ShouldEqual, int64(8))
		So(getCallCount, ShouldEqual, 2)
	})
}

func TestService_createUserWorkbench_DefaultNameI18n(t *testing.T) {
	Convey("createUserWorkbench should save default i18n name for all languages", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
		}

		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GenerateWorkbenchId",
			func(_ *Service, _ context.Context) (int64, error) {
				return 2001, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "CreateCustomWorkbenchWithId",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, wb *workbench_mod.DaoWorkbench) error {
				So(wb, ShouldNotBeNil)
				So(wb.WorkbenchId, ShouldEqual, int64(2001))
				So(wb.CreatorID, ShouldEqual, int64(101))
				So(wb.WorkbenchDimension, ShouldEqual, workbench_mod.WorkbenchDimensionUser)
				return nil
			})
		callOrder := make([]string, 0, 2)
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "CreateCustomWorkbenchMembers",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64, _ []*workbench_mod.DaoWorkbenchMember) error {
				callOrder = append(callOrder, "members")
				return nil
			})

		saveCalled := false
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "saveWorkbenchNameI18nData",
			func(_ *Service, _ context.Context, workbenchId, corpId int64, i18nData []*i18n_mod.I18nRespData) error {
				callOrder = append(callOrder, "i18n")
				saveCalled = true
				So(workbenchId, ShouldEqual, int64(2001))
				So(corpId, ShouldEqual, int64(100))
				So(len(i18nData), ShouldEqual, len(i18n_mod.GetSupportMLang()))
				for _, item := range i18nData {
					So(item.Columns[i18n_mod.KeyWorkbenchName], ShouldNotEqual, "")
				}
				return nil
			})

		id, err := svc.createUserWorkbench(context.Background(), 100, 101)
		So(err, ShouldBeNil)
		So(id, ShouldEqual, int64(2001))
		So(saveCalled, ShouldBeTrue)
		So(callOrder, ShouldResemble, []string{"i18n", "members"})
	})

	Convey("createUserWorkbench should rollback when save i18n failed", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
		}

		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GenerateWorkbenchId",
			func(_ *Service, _ context.Context) (int64, error) {
				return 2002, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "CreateCustomWorkbenchWithId",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, wb *workbench_mod.DaoWorkbench) error {
				So(wb, ShouldNotBeNil)
				So(wb.WorkbenchId, ShouldEqual, int64(2002))
				So(wb.CreatorID, ShouldEqual, int64(101))
				So(wb.WorkbenchDimension, ShouldEqual, workbench_mod.WorkbenchDimensionUser)
				return nil
			})
		membersCalled := false
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "CreateCustomWorkbenchMembers",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64, _ []*workbench_mod.DaoWorkbenchMember) error {
				membersCalled = true
				return nil
			})

		rolledBack := false
		customStub.patches.ApplyMethod(reflect.TypeOf(cwdao.CustomWorkbenchDaoDaoImpl{}), "DeleteCustomWorkbenchByID",
			func(_ cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, workbenchId int64) error {
				So(workbenchId, ShouldEqual, int64(2002))
				rolledBack = true
				return nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "saveWorkbenchNameI18nData",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ []*i18n_mod.I18nRespData) error {
				return model.ErrDBKeyDuplicate
			})

		_, err := svc.createUserWorkbench(context.Background(), 100, 101)
		So(err, ShouldNotBeNil)
		So(rolledBack, ShouldBeTrue)
		So(membersCalled, ShouldBeFalse)
	})
}

func TestService_GetCustomWorkbenchSettingByUserV2_HiddenUserWorkbench(t *testing.T) {
	Convey("v2 setting should hide user workbench when is_hidden=true", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
			setting:      &rpc.WorkspaceSettingRepoImpl{},
		}

		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "GetUserWorkspaceSwitch",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "queryWorkbenchSortSetting",
			func(_ *Service, _ context.Context, _ int64) (*settingv3.WorkbenchSortSetting, error) {
				return &settingv3.WorkbenchSortSetting{}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getUserWorkbenchOrders",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device, _ *settingv3.WorkbenchSortSetting) ([]*workbench_mod.WorkbenchItem, map[int64]bool, map[int64]string, error) {
				return []*workbench_mod.WorkbenchItem{
						{ID: 1001, Name: "企业工作台", IsHidden: workbench_mod.WorkbenchVisibleShow},
						{ID: 2001, Name: "个人工作台", IsHidden: workbench_mod.WorkbenchVisibleHidden},
					},
					map[int64]bool{2001: true},
					map[int64]string{1001: workbench_mod.WorkbenchDimensionCompany, 2001: workbench_mod.WorkbenchDimensionUser},
					nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getVisitedWorkbenchSet",
			func(_ *Service, _ context.Context, _ int64, _ []int64) (map[int64]bool, error) {
				return map[int64]bool{}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "EnsureUserWorkbenchMeta",
			func(_ *Service, _ context.Context, _ int64, _ int64) (int64, error) {
				return 2001, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GetCustomWorkbenchsOrderWithCache",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ workbench_mod.WorkbenchOrderClientType) (*workbench_mod.WorkbenchUserOrderAndVisibleCache, error) {
				return &workbench_mod.WorkbenchUserOrderAndVisibleCache{
					VisibleMap: map[int64]workbench_mod.WorkbenchVisibleType{
						2001: workbench_mod.WorkbenchVisibleHidden,
					},
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, id int64) (*workbench_mod.DaoWorkbench, error) {
				if id == 2001 {
					return &workbench_mod.DaoWorkbench{
						WorkbenchId:        2001,
						Name:               "个人工作台",
						Status:             workbench_mod.WorkbenchStatusActive,
						DisplayClient:      workbench_mod.DisplayClientAll,
						WorkbenchDimension: workbench_mod.WorkbenchDimensionUser,
						Ctime:              conf.DefaultCustomWorkbenchCutoffTimeline + 1,
						Utime:              2,
					}, nil
				}
				return nil, model.ErrNoRows
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchByIDs",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ []int64) ([]*workbench_mod.DaoWorkbench, error) {
				return []*workbench_mod.DaoWorkbench{
					{Id: 1001, WorkbenchId: 1001, Ctime: conf.DefaultCustomWorkbenchCutoffTimeline + 1, Utime: 1},
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "overwriteWorkbenchsI18nName",
			func(_ *Service, _ context.Context, _ []*workbench_mod.ResponseWorkbenchBrief) error {
				return nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "IsCustomWorkspaceOn",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return false, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "IsDefaultWorkbenchOn",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getDefaultWorkbenchIsHidden",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GetWorkbenchListStyleByCompId",
			func(_ *Service, _ context.Context, _ int64, _ *pkg.Device) (workbench_mod.WorkbenchListStyle, error) {
				return workbench_mod.WorkbenchListStyleTabs, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "setWorkbenchVisibility",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ int64, _ bool) error {
				return nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "ensureDefaultWorkbenchVisibleOnFallback",
			func(_ *Service, _ context.Context, _ int64, _ int64) error {
				return nil
			})
		resp, err := svc.GetCustomWorkbenchSettingByUserV2(context.Background(), 1, 2, &pkg.Device{Platform: "pc"})
		So(err, ShouldBeNil)
		So(resp, ShouldNotBeNil)
		So(resp.CustomWorkbench, ShouldNotBeNil)
		So(resp.CustomWorkbench.UserWorkbenchs, ShouldBeNil)
		So(len(resp.CustomWorkbench.Workbenchs), ShouldEqual, 1)
		So(resp.CustomWorkbench.Workbenchs[0].Id, ShouldEqual, int64(1001))
		So(resp.DefaultWorkbenchVisible, ShouldBeFalse)
	})

	Convey("v2 setting should force default workbench visible when no workbench data returned", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
			setting:      &rpc.WorkspaceSettingRepoImpl{},
		}

		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "GetUserWorkspaceSwitch",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return false, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "queryWorkbenchSortSetting",
			func(_ *Service, _ context.Context, _ int64) (*settingv3.WorkbenchSortSetting, error) {
				return &settingv3.WorkbenchSortSetting{}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getUserWorkbenchOrders",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device, _ *settingv3.WorkbenchSortSetting) ([]*workbench_mod.WorkbenchItem, map[int64]bool, map[int64]string, error) {
				return []*workbench_mod.WorkbenchItem{}, map[int64]bool{}, map[int64]string{}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getVisitedWorkbenchSet",
			func(_ *Service, _ context.Context, _ int64, _ []int64) (map[int64]bool, error) {
				return map[int64]bool{}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchByIDs",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ []int64) ([]*workbench_mod.DaoWorkbench, error) {
				return []*workbench_mod.DaoWorkbench{}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "IsCustomWorkspaceOn",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return false, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "IsDefaultWorkbenchOn",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getDefaultWorkbenchIsHidden",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GetWorkbenchListStyleByCompId",
			func(_ *Service, _ context.Context, _ int64, _ *pkg.Device) (workbench_mod.WorkbenchListStyle, error) {
				return workbench_mod.WorkbenchListStyleTabs, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "setWorkbenchVisibility",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ int64, _ bool) error {
				return nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "ensureDefaultWorkbenchVisibleOnFallback",
			func(_ *Service, _ context.Context, _ int64, _ int64) error {
				return nil
			})

		resp, err := svc.GetCustomWorkbenchSettingByUserV2(context.Background(), 1, 2, &pkg.Device{Platform: "pc"})
		So(err, ShouldBeNil)
		So(resp, ShouldNotBeNil)
		So(resp.CustomWorkbench, ShouldNotBeNil)
		So(len(resp.CustomWorkbench.Workbenchs), ShouldEqual, 0)
		So(resp.CustomWorkbench.UserWorkbenchs, ShouldBeNil)
		So(resp.DefaultWorkbenchVisible, ShouldBeTrue)
	})
}

func TestService_GetCustomWorkbenchSettingByUser_DefaultWorkbenchVisible(t *testing.T) {
	Convey("v1 setting should expose default_workbench_visible", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()
		oldConf := conf.Conf
		conf.Conf = &conf.Config{PrivateProductCode: "yundoc_lite"}
		defer func() { conf.Conf = oldConf }()

		svc := &Service{
			setting: &rpc.WorkspaceSettingRepoImpl{},
		}

		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "queryWorkbenchSortSetting",
			func(_ *Service, _ context.Context, _ int64) (*settingv3.WorkbenchSortSetting, error) {
				return &settingv3.WorkbenchSortSetting{}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GetCustomWorkbenchsOrderWithCache",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ workbench_mod.WorkbenchOrderClientType) (*workbench_mod.WorkbenchUserOrderAndVisibleCache, error) {
				return &workbench_mod.WorkbenchUserOrderAndVisibleCache{VisibleMap: map[int64]workbench_mod.WorkbenchVisibleType{}}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "GetUserWorkspaceSwitch",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getAvailableWorkbenchsByUser",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device) ([]*workbench_mod.ResponseWorkbenchBrief, map[int64]bool, map[int64]string, error) {
				return []*workbench_mod.ResponseWorkbenchBrief{
						{Id: 1001, Name: "企业工作台", Utime: 1},
						{Id: 2001, Name: "个人工作台", Utime: 2},
					},
					map[int64]bool{2001: true},
					map[int64]string{1001: workbench_mod.WorkbenchDimensionCompany, 2001: workbench_mod.WorkbenchDimensionUser},
					nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "IsCustomWorkspaceOn",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return false, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "IsDefaultWorkbenchOn",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getDefaultWorkbenchIsHidden",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GetWorkbenchListStyleByCompId",
			func(_ *Service, _ context.Context, _ int64, _ *pkg.Device) (workbench_mod.WorkbenchListStyle, error) {
				return workbench_mod.WorkbenchListStyleTabs, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "setWorkbenchVisibility",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ int64, _ bool) error {
				return nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "ensureDefaultWorkbenchVisibleOnFallback",
			func(_ *Service, _ context.Context, _ int64, _ int64) error {
				return nil
			})

		resp, err := svc.GetCustomWorkbenchSettingByUser(context.Background(), 1, 2, &pkg.Device{Platform: "pc"})
		So(err, ShouldBeNil)
		So(resp, ShouldNotBeNil)
		So(resp.CustomWorkbench, ShouldNotBeNil)
		So(resp.CustomWorkbench.UserWorkbenchs, ShouldNotBeNil)
		So(resp.CustomWorkbench.UserWorkbenchs.Id, ShouldEqual, int64(2001))
		So(len(resp.CustomWorkbench.Workbenchs), ShouldEqual, 1)
		So(resp.DefaultWorkbenchVisible, ShouldBeFalse)
		So(resp.WebWorkbench, ShouldNotBeNil)
		So(resp.WebWorkbench.On, ShouldBeFalse)
	})

	Convey("v1 setting should force default workbench visible when no workbench data returned", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()
		oldConf := conf.Conf
		conf.Conf = &conf.Config{PrivateProductCode: "yundoc_lite"}
		defer func() { conf.Conf = oldConf }()

		svc := &Service{
			setting: &rpc.WorkspaceSettingRepoImpl{},
		}

		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "queryWorkbenchSortSetting",
			func(_ *Service, _ context.Context, _ int64) (*settingv3.WorkbenchSortSetting, error) {
				return &settingv3.WorkbenchSortSetting{}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GetCustomWorkbenchsOrderWithCache",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ workbench_mod.WorkbenchOrderClientType) (*workbench_mod.WorkbenchUserOrderAndVisibleCache, error) {
				return &workbench_mod.WorkbenchUserOrderAndVisibleCache{VisibleMap: map[int64]workbench_mod.WorkbenchVisibleType{}}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "GetUserWorkspaceSwitch",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return false, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getAvailableWorkbenchsByUser",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device) ([]*workbench_mod.ResponseWorkbenchBrief, map[int64]bool, map[int64]string, error) {
				return []*workbench_mod.ResponseWorkbenchBrief{}, map[int64]bool{}, map[int64]string{}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "IsCustomWorkspaceOn",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return false, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "IsDefaultWorkbenchOn",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getDefaultWorkbenchIsHidden",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GetWorkbenchListStyleByCompId",
			func(_ *Service, _ context.Context, _ int64, _ *pkg.Device) (workbench_mod.WorkbenchListStyle, error) {
				return workbench_mod.WorkbenchListStyleTabs, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "setWorkbenchVisibility",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ int64, _ bool) error {
				return nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "ensureDefaultWorkbenchVisibleOnFallback",
			func(_ *Service, _ context.Context, _ int64, _ int64) error {
				return nil
			})

		resp, err := svc.GetCustomWorkbenchSettingByUser(context.Background(), 1, 2, &pkg.Device{Platform: "pc"})
		So(err, ShouldBeNil)
		So(resp, ShouldNotBeNil)
		So(resp.CustomWorkbench, ShouldNotBeNil)
		So(len(resp.CustomWorkbench.Workbenchs), ShouldEqual, 0)
		So(resp.CustomWorkbench.UserWorkbenchs, ShouldBeNil)
		So(resp.CustomWorkbench.UserWorkbenchsList, ShouldBeNil)
		So(resp.DefaultWorkbenchVisible, ShouldBeTrue)
	})

	Convey("v1: user workspace off must omit user_workbenches even if user-dimension data exists", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()
		oldConf := conf.Conf
		conf.Conf = &conf.Config{PrivateProductCode: "yundoc_lite"}
		defer func() { conf.Conf = oldConf }()

		svc := &Service{
			setting: &rpc.WorkspaceSettingRepoImpl{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "queryWorkbenchSortSetting",
			func(_ *Service, _ context.Context, _ int64) (*settingv3.WorkbenchSortSetting, error) {
				return &settingv3.WorkbenchSortSetting{}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GetCustomWorkbenchsOrderWithCache",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ workbench_mod.WorkbenchOrderClientType) (*workbench_mod.WorkbenchUserOrderAndVisibleCache, error) {
				return &workbench_mod.WorkbenchUserOrderAndVisibleCache{VisibleMap: map[int64]workbench_mod.WorkbenchVisibleType{}}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "GetUserWorkspaceSwitch",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return false, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getAvailableWorkbenchsByUser",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device) ([]*workbench_mod.ResponseWorkbenchBrief, map[int64]bool, map[int64]string, error) {
				return []*workbench_mod.ResponseWorkbenchBrief{
						{Id: 1001, Name: "企业工作台", Utime: 1},
						{Id: 2001, Name: "个人工作台", Utime: 2},
					},
					map[int64]bool{2001: true},
					map[int64]string{1001: workbench_mod.WorkbenchDimensionCompany, 2001: workbench_mod.WorkbenchDimensionUser},
					nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "IsCustomWorkspaceOn",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return false, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getDefaultWorkbenchIsHidden",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device) (bool, error) {
				return false, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GetWorkbenchListStyleByCompId",
			func(_ *Service, _ context.Context, _ int64, _ *pkg.Device) (workbench_mod.WorkbenchListStyle, error) {
				return workbench_mod.WorkbenchListStyleTabs, nil
			})

		resp, err := svc.GetCustomWorkbenchSettingByUser(context.Background(), 1, 2, &pkg.Device{Platform: "pc"})
		So(err, ShouldBeNil)
		So(resp.UserWorkbenchEnabled, ShouldBeFalse)
		So(resp.CustomWorkbench.UserWorkbenchs, ShouldBeNil)
		So(resp.CustomWorkbench.UserWorkbenchsList, ShouldBeNil)
		So(len(resp.CustomWorkbench.Workbenchs), ShouldEqual, 1)
		So(resp.CustomWorkbench.Workbenchs[0].Id, ShouldEqual, int64(1001))
	})
}

func TestService_GetCustomWorkbenchSettingByUser_ReturnsUserWorkbenchWhenEnabledAndNotHidden(t *testing.T) {
	Convey("v1: user workspace on and personal workbench not omitted must return UserWorkbenchs", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()
		oldConf := conf.Conf
		conf.Conf = &conf.Config{PrivateProductCode: "yundoc_lite"}
		defer func() { conf.Conf = oldConf }()

		svc := &Service{
			setting: &rpc.WorkspaceSettingRepoImpl{},
		}

		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "GetUserWorkspaceSwitch",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getAvailableWorkbenchsByUser",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device) ([]*workbench_mod.ResponseWorkbenchBrief, map[int64]bool, map[int64]string, error) {
				return []*workbench_mod.ResponseWorkbenchBrief{
						{Id: 1001, Name: "企业工作台", Utime: 1},
						{Id: 2001, Name: "个人工作台", Utime: 2},
					},
					map[int64]bool{2001: true},
					map[int64]string{1001: workbench_mod.WorkbenchDimensionCompany, 2001: workbench_mod.WorkbenchDimensionUser},
					nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "omitPersonalWorkbenchForWorkbenchSetting",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ int64, _ *pkg.Device) (bool, error) {
				return false, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "IsCustomWorkspaceOn",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return false, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "IsDefaultWorkbenchOn",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getDefaultWorkbenchIsHidden",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GetWorkbenchListStyleByCompId",
			func(_ *Service, _ context.Context, _ int64, _ *pkg.Device) (workbench_mod.WorkbenchListStyle, error) {
				return workbench_mod.WorkbenchListStyleTabs, nil
			})

		resp, err := svc.GetCustomWorkbenchSettingByUser(context.Background(), 1, 2, &pkg.Device{Platform: "pc"})
		So(err, ShouldBeNil)
		So(resp, ShouldNotBeNil)
		So(resp.UserWorkbenchEnabled, ShouldBeTrue)
		So(resp.CustomWorkbench, ShouldNotBeNil)
		So(resp.CustomWorkbench.UserWorkbenchs, ShouldNotBeNil)
		So(resp.CustomWorkbench.UserWorkbenchs.Id, ShouldEqual, int64(2001))
		So(resp.CustomWorkbench.UserWorkbenchs.Name, ShouldEqual, "个人工作台")
		So(len(resp.CustomWorkbench.Workbenchs), ShouldEqual, 1)
		So(resp.CustomWorkbench.Workbenchs[0].Id, ShouldEqual, int64(1001))
	})

	Convey("v1: visible map explicit show must not strip UserWorkbenchs", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()
		oldConf := conf.Conf
		conf.Conf = &conf.Config{PrivateProductCode: "yundoc_lite"}
		defer func() { conf.Conf = oldConf }()

		svc := &Service{
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
			setting:      &rpc.WorkspaceSettingRepoImpl{},
		}

		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "GetUserWorkspaceSwitch",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getAvailableWorkbenchsByUser",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device) ([]*workbench_mod.ResponseWorkbenchBrief, map[int64]bool, map[int64]string, error) {
				return []*workbench_mod.ResponseWorkbenchBrief{
						{Id: 1001, Name: "企业工作台", Utime: 1},
						{Id: 2001, Name: "个人工作台", Utime: 2},
					},
					map[int64]bool{2001: true},
					map[int64]string{1001: workbench_mod.WorkbenchDimensionCompany, 2001: workbench_mod.WorkbenchDimensionUser},
					nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "queryWorkbenchSortSetting",
			func(_ *Service, _ context.Context, _ int64) (*settingv3.WorkbenchSortSetting, error) {
				return &settingv3.WorkbenchSortSetting{}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GetCustomWorkbenchsOrderWithCache",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ workbench_mod.WorkbenchOrderClientType) (*workbench_mod.WorkbenchUserOrderAndVisibleCache, error) {
				return &workbench_mod.WorkbenchUserOrderAndVisibleCache{
					VisibleMap: map[int64]workbench_mod.WorkbenchVisibleType{
						2001: workbench_mod.WorkbenchVisibleShow,
					},
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, id int64) (*workbench_mod.DaoWorkbench, error) {
				if id == 2001 {
					return &workbench_mod.DaoWorkbench{WorkbenchId: 2001, Pinned: workbench_mod.PinnedFalse}, nil
				}
				return nil, model.ErrNoRows
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "IsCustomWorkspaceOn",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return false, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "IsDefaultWorkbenchOn",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getDefaultWorkbenchIsHidden",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GetWorkbenchListStyleByCompId",
			func(_ *Service, _ context.Context, _ int64, _ *pkg.Device) (workbench_mod.WorkbenchListStyle, error) {
				return workbench_mod.WorkbenchListStyleTabs, nil
			})

		resp, err := svc.GetCustomWorkbenchSettingByUser(context.Background(), 1, 2, &pkg.Device{Platform: "pc"})
		So(err, ShouldBeNil)
		So(resp.CustomWorkbench.UserWorkbenchs, ShouldNotBeNil)
		So(resp.CustomWorkbench.UserWorkbenchs.Id, ShouldEqual, int64(2001))
	})

	Convey("v1: should fallback load personal workbench when top list omits it", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()
		oldConf := conf.Conf
		conf.Conf = &conf.Config{PrivateProductCode: "yundoc_lite"}
		defer func() { conf.Conf = oldConf }()

		svc := &Service{
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
			setting:      &rpc.WorkspaceSettingRepoImpl{},
		}

		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "GetUserWorkspaceSwitch",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getAvailableWorkbenchsByUser",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device) ([]*workbench_mod.ResponseWorkbenchBrief, map[int64]bool, map[int64]string, error) {
				return []*workbench_mod.ResponseWorkbenchBrief{
						{Id: 1001, Name: "企业工作台", Utime: 1},
					},
					map[int64]bool{},
					map[int64]string{1001: workbench_mod.WorkbenchDimensionCompany},
					nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "EnsureUserWorkbenchMeta",
			func(_ *Service, _ context.Context, _ int64, _ int64) (int64, error) {
				return 2001, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getUserWorkbenchIDForSetting",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device) (int64, error) {
				return 2001, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, id int64) (*workbench_mod.DaoWorkbench, error) {
				if id == 2001 {
					return &workbench_mod.DaoWorkbench{
						WorkbenchId:        2001,
						Name:               "个人工作台",
						Status:             workbench_mod.WorkbenchStatusActive,
						DisplayClient:      workbench_mod.DisplayClientAll,
						WorkbenchDimension: workbench_mod.WorkbenchDimensionUser,
						Ctime:              conf.DefaultCustomWorkbenchCutoffTimeline + 1,
						Utime:              2,
					}, nil
				}
				return nil, model.ErrNoRows
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getVisitedWorkbenchSet",
			func(_ *Service, _ context.Context, _ int64, _ []int64) (map[int64]bool, error) {
				return map[int64]bool{}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "overwriteWorkbenchsI18nName",
			func(_ *Service, _ context.Context, _ []*workbench_mod.ResponseWorkbenchBrief) error {
				return nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "omitPersonalWorkbenchForWorkbenchSetting",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ int64, _ *pkg.Device) (bool, error) {
				return false, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "IsCustomWorkspaceOn",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return false, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "IsDefaultWorkbenchOn",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getDefaultWorkbenchIsHidden",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GetWorkbenchListStyleByCompId",
			func(_ *Service, _ context.Context, _ int64, _ *pkg.Device) (workbench_mod.WorkbenchListStyle, error) {
				return workbench_mod.WorkbenchListStyleTabs, nil
			})

		resp, err := svc.GetCustomWorkbenchSettingByUser(context.Background(), 1, 2, &pkg.Device{Platform: "pc"})
		So(err, ShouldBeNil)
		So(resp.CustomWorkbench.UserWorkbenchs, ShouldNotBeNil)
		So(resp.CustomWorkbench.UserWorkbenchs.Id, ShouldEqual, int64(2001))
		So(len(resp.CustomWorkbench.Workbenchs), ShouldEqual, 1)
		So(resp.CustomWorkbench.Workbenchs[0].Id, ShouldEqual, int64(1001))
	})
}

func TestService_GetCustomWorkbenchSettingByUserV2_ReturnsUserWorkbenchWhenEnabledAndNotHidden(t *testing.T) {
	Convey("v2: user workspace on and user workbench visible must return UserWorkbenchs", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
			setting:      &rpc.WorkspaceSettingRepoImpl{},
		}

		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "GetUserWorkspaceSwitch",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "queryWorkbenchSortSetting",
			func(_ *Service, _ context.Context, _ int64) (*settingv3.WorkbenchSortSetting, error) {
				return &settingv3.WorkbenchSortSetting{}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getUserWorkbenchOrders",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device, _ *settingv3.WorkbenchSortSetting) ([]*workbench_mod.WorkbenchItem, map[int64]bool, map[int64]string, error) {
				return []*workbench_mod.WorkbenchItem{
						{ID: 1001, Name: "企业工作台", IsHidden: workbench_mod.WorkbenchVisibleShow},
						{ID: 2001, Name: "个人工作台", IsHidden: workbench_mod.WorkbenchVisibleShow},
					},
					map[int64]bool{2001: true},
					map[int64]string{1001: workbench_mod.WorkbenchDimensionCompany, 2001: workbench_mod.WorkbenchDimensionUser},
					nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getVisitedWorkbenchSet",
			func(_ *Service, _ context.Context, _ int64, _ []int64) (map[int64]bool, error) {
				return map[int64]bool{}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getUserWorkbenchIDForSetting",
			func(_ *Service, _ context.Context, _ int64, _ int64) (int64, error) {
				return 2001, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "IsWorkbenchVisible",
			func(_ *Service, _ context.Context, _ *workbench_mod.DaoWorkbench, _ *pkg.Device) bool {
				return true
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GetCustomWorkbenchsOrderWithCache",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ workbench_mod.WorkbenchOrderClientType) (*workbench_mod.WorkbenchUserOrderAndVisibleCache, error) {
				return &workbench_mod.WorkbenchUserOrderAndVisibleCache{
					VisibleMap: map[int64]workbench_mod.WorkbenchVisibleType{},
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, id int64) (*workbench_mod.DaoWorkbench, error) {
				if id == 2001 {
					return &workbench_mod.DaoWorkbench{
						WorkbenchId:        2001,
						Name:               "个人工作台",
						Status:             workbench_mod.WorkbenchStatusActive,
						DisplayClient:      workbench_mod.DisplayClientAll,
						WorkbenchDimension: workbench_mod.WorkbenchDimensionUser,
						Ctime:              conf.DefaultCustomWorkbenchCutoffTimeline + 1,
						Utime:              2,
					}, nil
				}
				return nil, model.ErrNoRows
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchByIDs",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ []int64) ([]*workbench_mod.DaoWorkbench, error) {
				return []*workbench_mod.DaoWorkbench{
					{Id: 1001, WorkbenchId: 1001, Ctime: conf.DefaultCustomWorkbenchCutoffTimeline + 1, Utime: 1, Status: workbench_mod.WorkbenchStatusActive},
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "overwriteWorkbenchsI18nName",
			func(_ *Service, _ context.Context, _ []*workbench_mod.ResponseWorkbenchBrief) error {
				return nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "IsCustomWorkspaceOn",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return false, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "IsDefaultWorkbenchOn",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getDefaultWorkbenchIsHidden",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GetWorkbenchListStyleByCompId",
			func(_ *Service, _ context.Context, _ int64, _ *pkg.Device) (workbench_mod.WorkbenchListStyle, error) {
				return workbench_mod.WorkbenchListStyleTabs, nil
			})

		resp, err := svc.GetCustomWorkbenchSettingByUserV2(context.Background(), 1, 2, &pkg.Device{Platform: "pc"})
		So(err, ShouldBeNil)
		So(resp, ShouldNotBeNil)
		So(resp.UserWorkbenchEnabled, ShouldBeTrue)
		So(resp.CustomWorkbench, ShouldNotBeNil)
		So(resp.CustomWorkbench.UserWorkbenchs, ShouldNotBeNil)
		So(resp.CustomWorkbench.UserWorkbenchs.Id, ShouldEqual, int64(2001))
		So(resp.CustomWorkbench.UserWorkbenchs.Name, ShouldEqual, "个人工作台")
		So(len(resp.CustomWorkbench.UserWorkbenchsList), ShouldEqual, 1)
		So(resp.CustomWorkbench.UserWorkbenchsList[0].Id, ShouldEqual, int64(2001))
		So(resp.CustomWorkbench.UserWorkbenchsList[0].IsOwner, ShouldBeTrue)
		So(len(resp.CustomWorkbench.Workbenchs), ShouldEqual, 1)
		So(resp.CustomWorkbench.Workbenchs[0].Id, ShouldEqual, int64(1001))
	})

	Convey("v2: visible map explicit show for user workbench id still returns UserWorkbenchs", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
			setting:      &rpc.WorkspaceSettingRepoImpl{},
		}

		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "GetUserWorkspaceSwitch",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "queryWorkbenchSortSetting",
			func(_ *Service, _ context.Context, _ int64) (*settingv3.WorkbenchSortSetting, error) {
				return &settingv3.WorkbenchSortSetting{}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getUserWorkbenchOrders",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device, _ *settingv3.WorkbenchSortSetting) ([]*workbench_mod.WorkbenchItem, map[int64]bool, map[int64]string, error) {
				return []*workbench_mod.WorkbenchItem{
						{ID: 1001, Name: "企业工作台", IsHidden: workbench_mod.WorkbenchVisibleShow},
					},
					map[int64]bool{},
					map[int64]string{1001: workbench_mod.WorkbenchDimensionCompany},
					nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getVisitedWorkbenchSet",
			func(_ *Service, _ context.Context, _ int64, _ []int64) (map[int64]bool, error) {
				return map[int64]bool{}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getUserWorkbenchIDForSetting",
			func(_ *Service, _ context.Context, _ int64, _ int64) (int64, error) {
				return 2001, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "IsWorkbenchVisible",
			func(_ *Service, _ context.Context, _ *workbench_mod.DaoWorkbench, _ *pkg.Device) bool {
				return true
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GetCustomWorkbenchsOrderWithCache",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ workbench_mod.WorkbenchOrderClientType) (*workbench_mod.WorkbenchUserOrderAndVisibleCache, error) {
				return &workbench_mod.WorkbenchUserOrderAndVisibleCache{
					VisibleMap: map[int64]workbench_mod.WorkbenchVisibleType{
						2001: workbench_mod.WorkbenchVisibleShow,
					},
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, id int64) (*workbench_mod.DaoWorkbench, error) {
				if id == 2001 {
					return &workbench_mod.DaoWorkbench{
						WorkbenchId:        2001,
						Name:               "个人工作台",
						Status:             workbench_mod.WorkbenchStatusActive,
						DisplayClient:      workbench_mod.DisplayClientAll,
						WorkbenchDimension: workbench_mod.WorkbenchDimensionUser,
						Ctime:              conf.DefaultCustomWorkbenchCutoffTimeline + 1,
						Utime:              2,
					}, nil
				}
				return nil, model.ErrNoRows
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchByIDs",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ []int64) ([]*workbench_mod.DaoWorkbench, error) {
				return []*workbench_mod.DaoWorkbench{
					{Id: 1001, WorkbenchId: 1001, Ctime: conf.DefaultCustomWorkbenchCutoffTimeline + 1, Utime: 1, Status: workbench_mod.WorkbenchStatusActive},
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "overwriteWorkbenchsI18nName",
			func(_ *Service, _ context.Context, _ []*workbench_mod.ResponseWorkbenchBrief) error {
				return nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "IsCustomWorkspaceOn",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return false, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "IsDefaultWorkbenchOn",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getDefaultWorkbenchIsHidden",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GetWorkbenchListStyleByCompId",
			func(_ *Service, _ context.Context, _ int64, _ *pkg.Device) (workbench_mod.WorkbenchListStyle, error) {
				return workbench_mod.WorkbenchListStyleTabs, nil
			})

		resp, err := svc.GetCustomWorkbenchSettingByUserV2(context.Background(), 1, 2, &pkg.Device{Platform: "pc"})
		So(err, ShouldBeNil)
		So(resp.CustomWorkbench.UserWorkbenchs, ShouldNotBeNil)
		So(resp.CustomWorkbench.UserWorkbenchs.Id, ShouldEqual, int64(2001))
	})
}

func TestService_getDefaultWorkbenchIsHidden(t *testing.T) {
	Convey("should return true when default workbench sentinel id is hidden", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{}
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GetCustomWorkbenchsOrderWithCache",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ workbench_mod.WorkbenchOrderClientType) (*workbench_mod.WorkbenchUserOrderAndVisibleCache, error) {
				return &workbench_mod.WorkbenchUserOrderAndVisibleCache{
					VisibleMap: map[int64]workbench_mod.WorkbenchVisibleType{
						workbench_mod.DefaultWorkbenchVirtualID: workbench_mod.WorkbenchVisibleHidden,
					},
				}, nil
			})

		hidden, err := svc.getDefaultWorkbenchIsHidden(context.Background(), 1, 2, &pkg.Device{Platform: "pc"})
		So(err, ShouldBeNil)
		So(hidden, ShouldBeTrue)
	})

	Convey("should return false when no sentinel visible record", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{}
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GetCustomWorkbenchsOrderWithCache",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ workbench_mod.WorkbenchOrderClientType) (*workbench_mod.WorkbenchUserOrderAndVisibleCache, error) {
				return &workbench_mod.WorkbenchUserOrderAndVisibleCache{
					VisibleMap: map[int64]workbench_mod.WorkbenchVisibleType{},
				}, nil
			})

		hidden, err := svc.getDefaultWorkbenchIsHidden(context.Background(), 1, 2, &pkg.Device{Platform: "pc"})
		So(err, ShouldBeNil)
		So(hidden, ShouldBeFalse)
	})
}

func TestService_omitPersonalWorkbenchForWorkbenchSetting(t *testing.T) {
	Convey("omit=false when visible map has explicit show", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "queryWorkbenchSortSetting",
			func(_ *Service, _ context.Context, _ int64) (*settingv3.WorkbenchSortSetting, error) {
				return &settingv3.WorkbenchSortSetting{}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GetCustomWorkbenchsOrderWithCache",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ workbench_mod.WorkbenchOrderClientType) (*workbench_mod.WorkbenchUserOrderAndVisibleCache, error) {
				return &workbench_mod.WorkbenchUserOrderAndVisibleCache{
					VisibleMap: map[int64]workbench_mod.WorkbenchVisibleType{
						2001: workbench_mod.WorkbenchVisibleShow,
					},
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64) (*workbench_mod.DaoWorkbench, error) {
				return &workbench_mod.DaoWorkbench{Pinned: workbench_mod.PinnedFalse}, nil
			})

		omit, err := svc.omitPersonalWorkbenchForWorkbenchSetting(context.Background(), 1, 2, 2001, &pkg.Device{Platform: "pc"})
		So(err, ShouldBeNil)
		So(omit, ShouldBeFalse)
	})

	Convey("omit=true when visible map has hidden", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "queryWorkbenchSortSetting",
			func(_ *Service, _ context.Context, _ int64) (*settingv3.WorkbenchSortSetting, error) {
				return &settingv3.WorkbenchSortSetting{}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GetCustomWorkbenchsOrderWithCache",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ workbench_mod.WorkbenchOrderClientType) (*workbench_mod.WorkbenchUserOrderAndVisibleCache, error) {
				return &workbench_mod.WorkbenchUserOrderAndVisibleCache{
					VisibleMap: map[int64]workbench_mod.WorkbenchVisibleType{
						2001: workbench_mod.WorkbenchVisibleHidden,
					},
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64) (*workbench_mod.DaoWorkbench, error) {
				return &workbench_mod.DaoWorkbench{Pinned: workbench_mod.PinnedFalse}, nil
			})

		omit, err := svc.omitPersonalWorkbenchForWorkbenchSetting(context.Background(), 1, 2, 2001, &pkg.Device{Platform: "pc"})
		So(err, ShouldBeNil)
		So(omit, ShouldBeTrue)
	})
}

func TestService_upsertCustomWorkbenchContent(t *testing.T) {
	Convey("should create content when draft does not exist", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
			cache:        &customWorkbenchCache{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchContentByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64, _ workbench_mod.WorkbenchDraft) (*workbench_mod.DaoWorkbenchContent, error) {
				return nil, model.ErrNoRows
			})
		createCalled := false
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "CreateCustomWorkbenchContent",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, workbenchId int64, isDraft workbench_mod.WorkbenchDraft, pc, mobile, mobileWide string) error {
				createCalled = true
				So(workbenchId, ShouldEqual, int64(7001))
				So(isDraft, ShouldEqual, workbench_mod.WorkbenchDraftTrue)
				So(pc, ShouldEqual, `{"pc":"draft"}`)
				So(mobile, ShouldEqual, `{"mobile":"draft"}`)
				So(mobileWide, ShouldEqual, `{"mobile_wide":"draft"}`)
				return nil
			})
		updateCalled := false
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "UpdateCustomWorkbenchContentByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64, _ workbench_mod.WorkbenchDraft, _, _, _ string, _ int64) error {
				updateCalled = true
				return nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&customWorkbenchCache{}), "delCustomWorkbenchContent",
			func(_ *customWorkbenchCache, _ context.Context, _ int64, _ workbench_mod.WorkbenchDraft) error {
				return nil
			})

		err := svc.upsertCustomWorkbenchContent(context.Background(), 7001, workbench_mod.WorkbenchDraftTrue, `{"pc":"draft"}`, `{"mobile":"draft"}`, `{"mobile_wide":"draft"}`, 123)
		So(err, ShouldBeNil)
		So(createCalled, ShouldBeTrue)
		So(updateCalled, ShouldBeFalse)
	})

	Convey("should update content when draft already exists", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
			cache:        &customWorkbenchCache{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchContentByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64, _ workbench_mod.WorkbenchDraft) (*workbench_mod.DaoWorkbenchContent, error) {
				return &workbench_mod.DaoWorkbenchContent{WorkbenchId: 7002}, nil
			})
		createCalled := false
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "CreateCustomWorkbenchContent",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64, _ workbench_mod.WorkbenchDraft, _, _, _ string) error {
				createCalled = true
				return nil
			})
		updateCalled := false
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "UpdateCustomWorkbenchContentByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, workbenchId int64, isDraft workbench_mod.WorkbenchDraft, pc, mobile, mobileWide string, utime int64) error {
				updateCalled = true
				So(workbenchId, ShouldEqual, int64(7002))
				So(isDraft, ShouldEqual, workbench_mod.WorkbenchDraftTrue)
				So(pc, ShouldEqual, `{"pc":"updated"}`)
				So(mobile, ShouldEqual, `{"mobile":"updated"}`)
				So(mobileWide, ShouldEqual, `{"mobile_wide":"updated"}`)
				So(utime, ShouldEqual, int64(456))
				return nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&customWorkbenchCache{}), "delCustomWorkbenchContent",
			func(_ *customWorkbenchCache, _ context.Context, _ int64, _ workbench_mod.WorkbenchDraft) error {
				return nil
			})

		err := svc.upsertCustomWorkbenchContent(context.Background(), 7002, workbench_mod.WorkbenchDraftTrue, `{"pc":"updated"}`, `{"mobile":"updated"}`, `{"mobile_wide":"updated"}`, 456)
		So(err, ShouldBeNil)
		So(createCalled, ShouldBeFalse)
		So(updateCalled, ShouldBeTrue)
	})
}

func TestService_UpdateCustomWorkbenchForEditor_UpsertDraftWhenMissing(t *testing.T) {
	Convey("should create draft content on first save", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
			identity:     &rpc.IdentityRepoImpl{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64) (*workbench_mod.DaoWorkbench, error) {
				return &workbench_mod.DaoWorkbench{
					Id:                 7101,
					WorkbenchId:        7101,
					Name:               "个人工作台",
					Status:             workbench_mod.WorkbenchStatusActive,
					WorkbenchDimension: workbench_mod.WorkbenchDimensionUser,
				}, nil
			})
		upsertCalled := false
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "upsertCustomWorkbenchContent",
			func(_ *Service, _ context.Context, workbenchId int64, isDraft workbench_mod.WorkbenchDraft, pc, mobile, mobileWide string, utime int64) error {
				upsertCalled = true
				So(workbenchId, ShouldEqual, int64(7101))
				So(isDraft, ShouldEqual, workbench_mod.WorkbenchDraftTrue)
				So(pc, ShouldEqual, `{"type":"Root"}`)
				So(mobile, ShouldEqual, `{"type":"Root"}`)
				So(utime, ShouldBeGreaterThan, int64(0))
				return nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.IdentityRepoImpl{}), "AddAuditLog",
			func(_ *rpc.IdentityRepoImpl, _ context.Context, _ int64, _ int64, _ interface{}) error {
				return nil
			})

		resp, err := svc.UpdateCustomWorkbenchForEditor(context.Background(), 7101, 1, 2, &workbench_mod.RequestUpdateCustomWorkbenchForEditor{
			Content: &workbench_mod.RequestWorkbenchContent{
				PC:     `{"type":"Root"}`,
				Mobile: `{"type":"Root"}`,
			},
		})
		So(err, ShouldBeNil)
		So(resp, ShouldNotBeNil)
		So(upsertCalled, ShouldBeTrue)
	})
}

func TestService_ResetCustomWorkbenchForEditor_DefaultFormalForUserWhenMissing(t *testing.T) {
	Convey("should fallback to default content when user formal content missing", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
			identity:     &rpc.IdentityRepoImpl{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64) (*workbench_mod.DaoWorkbench, error) {
				return &workbench_mod.DaoWorkbench{
					Id:                 7201,
					WorkbenchId:        7201,
					Name:               "个人工作台",
					Status:             workbench_mod.WorkbenchStatusActive,
					WorkbenchDimension: workbench_mod.WorkbenchDimensionUser,
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchContentByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64, _ workbench_mod.WorkbenchDraft) (*workbench_mod.DaoWorkbenchContent, error) {
				return nil, model.ErrNoRows
			})
		upsertCalled := false
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "upsertCustomWorkbenchContent",
			func(_ *Service, _ context.Context, workbenchId int64, isDraft workbench_mod.WorkbenchDraft, pc, mobile, mobileWide string, utime int64) error {
				upsertCalled = true
				So(workbenchId, ShouldEqual, int64(7201))
				So(isDraft, ShouldEqual, workbench_mod.WorkbenchDraftTrue)
				So(pc, ShouldEqual, svc.genPcDefaultWorkbench())
				So(mobile, ShouldEqual, svc.genMobileDefaultWorkbench())
				So(utime, ShouldBeGreaterThan, int64(0))
				return nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.IdentityRepoImpl{}), "AddAuditLog",
			func(_ *rpc.IdentityRepoImpl, _ context.Context, _ int64, _ int64, _ interface{}) error {
				return nil
			})

		err := svc.ResetCustomWorkbenchForEditor(context.Background(), 7201, 1, 2)
		So(err, ShouldBeNil)
		So(upsertCalled, ShouldBeTrue)
	})
}

func TestService_CreateCustomWorkbenchReleaseApplication_UpsertDraftWhenMissing(t *testing.T) {
	Convey("should upsert draft before auto auditing user workbench release", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64) (*workbench_mod.DaoWorkbench, error) {
				return &workbench_mod.DaoWorkbench{
					Id:                 7301,
					WorkbenchId:        7301,
					Name:               "个人工作台",
					Status:             workbench_mod.WorkbenchStatusActive,
					WorkbenchDimension: workbench_mod.WorkbenchDimensionUser,
					CreatorID:          100,
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetLatestApplicationByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64) (*workbench_mod.DaoWorkbenchReleaseApplication, error) {
				return nil, model.ErrNoRows
			})
		upsertCalled := false
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "upsertCustomWorkbenchContent",
			func(_ *Service, _ context.Context, workbenchId int64, isDraft workbench_mod.WorkbenchDraft, pc, mobile, mobileWide string, utime int64) error {
				upsertCalled = true
				So(workbenchId, ShouldEqual, int64(7301))
				So(isDraft, ShouldEqual, workbench_mod.WorkbenchDraftTrue)
				So(pc, ShouldEqual, `{"type":"Root"}`)
				So(mobile, ShouldEqual, `{"type":"Root"}`)
				So(utime, ShouldBeGreaterThan, int64(0))
				return nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "CreateCustomWorkbenchReleaseApplication",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, app *workbench_mod.DaoWorkbenchReleaseApplication) (int64, error) {
				So(app.WorkbenchId, ShouldEqual, int64(7301))
				So(app.Status, ShouldEqual, workbench_mod.WorkbenchReleaseApplicationStatusPending)
				return 8801, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "CreateCustomWorkbenchPreviewByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, workbenchId int64, pc, mobile, mobileWide, token string) (int64, error) {
				So(workbenchId, ShouldEqual, int64(7301))
				So(pc, ShouldEqual, `{"type":"Root"}`)
				So(mobile, ShouldEqual, `{"type":"Root"}`)
				So(token, ShouldNotEqual, "")
				return 1, nil
			})
		auditCalled := false
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "AuditCustomWorkbenchReleaseApplication",
			func(_ *Service, _ context.Context, compId, operatorId, workbenchId int64, args *workbench_mod.RequestUpdateCustomWorkbenchReleaseApplication) error {
				auditCalled = true
				So(compId, ShouldEqual, int64(1))
				So(operatorId, ShouldEqual, int64(2))
				So(workbenchId, ShouldEqual, int64(7301))
				So(args.Action, ShouldEqual, workbench_mod.WorkbenchApplicationAuditActionPass)
				return nil
			})

		resp, err := svc.CreateCustomWorkbenchReleaseApplication(context.Background(), 1, 2, 7301, &workbench_mod.RequestCreateCustomWorkbenchReleaseApplication{
			Content: &workbench_mod.RequestWorkbenchContent{
				PC:     `{"type":"Root"}`,
				Mobile: `{"type":"Root"}`,
			},
			ReleaseType: workbench_mod.WorkbenchReleaseTypeSilent,
		})
		So(err, ShouldBeNil)
		So(resp, ShouldNotBeNil)
		So(resp.Id, ShouldEqual, int64(8801))
		So(upsertCalled, ShouldBeTrue)
		So(auditCalled, ShouldBeTrue)
	})

	Convey("should heal stale pending then create new user workbench release", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64) (*workbench_mod.DaoWorkbench, error) {
				return &workbench_mod.DaoWorkbench{
					Id:                 7302,
					WorkbenchId:        7302,
					Name:               "个人工作台",
					Status:             workbench_mod.WorkbenchStatusActive,
					WorkbenchDimension: workbench_mod.WorkbenchDimensionUser,
					CreatorID:          100,
				}, nil
			})
		getLatestN := 0
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetLatestApplicationByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64) (*workbench_mod.DaoWorkbenchReleaseApplication, error) {
				getLatestN++
				if getLatestN == 1 {
					return &workbench_mod.DaoWorkbenchReleaseApplication{
						Id:          99001,
						WorkbenchId: 7302,
						Status:      workbench_mod.WorkbenchReleaseApplicationStatusPending,
					}, nil
				}
				return &workbench_mod.DaoWorkbenchReleaseApplication{
					Id:          99001,
					WorkbenchId: 7302,
					Status:      workbench_mod.WorkbenchReleaseApplicationStatusApproved,
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "upsertCustomWorkbenchContent",
			func(_ *Service, _ context.Context, _ int64, _ workbench_mod.WorkbenchDraft, _, _, mobileWide string, _ int64) error {
				return nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "CreateCustomWorkbenchReleaseApplication",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ *workbench_mod.DaoWorkbenchReleaseApplication) (int64, error) {
				return 8802, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "CreateCustomWorkbenchPreviewByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64, _, _, _, _ string) (int64, error) {
				return 1, nil
			})
		auditCalls := 0
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "AuditCustomWorkbenchReleaseApplication",
			func(_ *Service, _ context.Context, _, _, _ int64, _ *workbench_mod.RequestUpdateCustomWorkbenchReleaseApplication) error {
				auditCalls++
				return nil
			})

		resp, err := svc.CreateCustomWorkbenchReleaseApplication(context.Background(), 1, 2, 7302, &workbench_mod.RequestCreateCustomWorkbenchReleaseApplication{
			Content: &workbench_mod.RequestWorkbenchContent{
				PC:     `{"type":"Root"}`,
				Mobile: `{"type":"Root"}`,
			},
			ReleaseType: workbench_mod.WorkbenchReleaseTypeSilent,
		})
		So(err, ShouldBeNil)
		So(resp, ShouldNotBeNil)
		So(resp.Id, ShouldEqual, int64(8802))
		So(auditCalls, ShouldEqual, 2)
	})
}

func TestService_AuditCustomWorkbenchReleaseApplication_UpsertFormalWhenMissing(t *testing.T) {
	Convey("should upsert formal content from draft when approving first user release", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()
		oldExchange := global.Exchange
		global.Exchange = statexchange.NewStatExchange()
		defer func() { global.Exchange = oldExchange }()

		svc := &Service{
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64) (*workbench_mod.DaoWorkbench, error) {
				return &workbench_mod.DaoWorkbench{
					Id:                 7401,
					WorkbenchId:        7401,
					Name:               "个人工作台",
					Status:             workbench_mod.WorkbenchStatusActive,
					WorkbenchDimension: workbench_mod.WorkbenchDimensionUser,
					CreatorID:          0,
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetLatestApplicationByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64) (*workbench_mod.DaoWorkbenchReleaseApplication, error) {
				return &workbench_mod.DaoWorkbenchReleaseApplication{
					Id:          9901,
					WorkbenchId: 7401,
					Status:      workbench_mod.WorkbenchReleaseApplicationStatusPending,
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "UpdateCustomWorkbenchReleaseApplication",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, appId int64, update *workbench_mod.DaoUpdateWorkbenchReleaseApplication) error {
				So(appId, ShouldEqual, int64(9901))
				So(update.Status, ShouldNotBeNil)
				So(*update.Status, ShouldEqual, workbench_mod.WorkbenchReleaseApplicationStatusApproved)
				return nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchContentByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, workbenchId int64, isDraft workbench_mod.WorkbenchDraft) (*workbench_mod.DaoWorkbenchContent, error) {
				So(workbenchId, ShouldEqual, int64(7401))
				So(isDraft, ShouldEqual, workbench_mod.WorkbenchDraftTrue)
				return &workbench_mod.DaoWorkbenchContent{
					WorkbenchId:   7401,
					PcContent:     `{"type":"Root"}`,
					MobileContent: `{"type":"Root"}`,
				}, nil
			})
		upsertCalled := false
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "upsertCustomWorkbenchContent",
			func(_ *Service, _ context.Context, workbenchId int64, isDraft workbench_mod.WorkbenchDraft, pc, mobile, mobileWide string, utime int64) error {
				upsertCalled = true
				So(workbenchId, ShouldEqual, int64(7401))
				So(isDraft, ShouldEqual, workbench_mod.WorkbenchDraftFalse)
				So(pc, ShouldEqual, `{"type":"Root"}`)
				So(mobile, ShouldEqual, `{"type":"Root"}`)
				So(utime, ShouldBeGreaterThan, int64(0))
				return nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "UpdateCustomWorkbenchUtime",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, workbenchId int64, utime int64) error {
				So(workbenchId, ShouldEqual, int64(7401))
				So(utime, ShouldBeGreaterThan, int64(0))
				return nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.IdentityRepoImpl{}), "AddAuditLog",
			func(_ *rpc.IdentityRepoImpl, _ context.Context, _ int64, _ int64, _ interface{}) error {
				return nil
			})

		err := svc.AuditCustomWorkbenchReleaseApplication(context.Background(), 1, 2, 7401, &workbench_mod.RequestUpdateCustomWorkbenchReleaseApplication{
			Action: workbench_mod.WorkbenchApplicationAuditActionPass,
		})
		So(err, ShouldBeNil)
		So(upsertCalled, ShouldBeTrue)
	})
}

func stubEnsureCanAuditPass() {
	customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "EnsureCanAuditWorkbenchApplication",
		func(_ *Service, _ context.Context, _, _, _ int64) error {
			return nil
		})
}

func TestService_WorkbenchApplicationIdempotent(t *testing.T) {
	Convey("Approved + pass should compensate formal write without notify", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()
		stubEnsureCanAuditPass()
		oldExchange := global.Exchange
		global.Exchange = statexchange.NewStatExchange()
		defer func() { global.Exchange = oldExchange }()

		svc := &Service{
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
		}
		upsertCalled := false
		utimeCalled := false
		notifyCalled := 0
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "notifyWorkbenchApplicationHandled",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ string, _ *workbench_mod.DaoWorkbench, _ *workbench_mod.DaoWorkbenchReleaseApplication) {
				notifyCalled++
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64) (*workbench_mod.DaoWorkbench, error) {
				return &workbench_mod.DaoWorkbench{
					Id:                 7402,
					WorkbenchId:        7402,
					Name:               "企业工作台",
					Status:             workbench_mod.WorkbenchStatusActive,
					WorkbenchDimension: workbench_mod.WorkbenchDimensionCompany,
					CreatorID:          9,
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetLatestApplicationByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64) (*workbench_mod.DaoWorkbenchReleaseApplication, error) {
				return &workbench_mod.DaoWorkbenchReleaseApplication{
					Id:          9902,
					WorkbenchId: 7402,
					Status:      workbench_mod.WorkbenchReleaseApplicationStatusApproved,
					Reason:      "ok",
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchContentByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, workbenchId int64, isDraft workbench_mod.WorkbenchDraft) (*workbench_mod.DaoWorkbenchContent, error) {
				So(workbenchId, ShouldEqual, int64(7402))
				So(isDraft, ShouldEqual, workbench_mod.WorkbenchDraftTrue)
				return &workbench_mod.DaoWorkbenchContent{
					WorkbenchId:   7402,
					PcContent:     `{"type":"Root"}`,
					MobileContent: `{"type":"Root"}`,
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "upsertCustomWorkbenchContent",
			func(_ *Service, _ context.Context, workbenchId int64, isDraft workbench_mod.WorkbenchDraft, _, _, mobileWide string, _ int64) error {
				upsertCalled = true
				So(workbenchId, ShouldEqual, int64(7402))
				So(isDraft, ShouldEqual, workbench_mod.WorkbenchDraftFalse)
				return nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "UpdateCustomWorkbenchUtime",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, workbenchId int64, _ int64) error {
				utimeCalled = true
				So(workbenchId, ShouldEqual, int64(7402))
				return nil
			})

		err := svc.AuditCustomWorkbenchReleaseApplication(context.Background(), 1, 2, 7402, &workbench_mod.RequestUpdateCustomWorkbenchReleaseApplication{
			Action: workbench_mod.WorkbenchApplicationAuditActionPass,
		})
		So(err, ShouldBeNil)
		So(upsertCalled, ShouldBeTrue)
		So(utimeCalled, ShouldBeTrue)
		So(notifyCalled, ShouldEqual, 0)
	})

	Convey("Approved + reject should return already handled", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()
		stubEnsureCanAuditPass()

		svc := &Service{
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
		}
		upsertCalled := false
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "upsertCustomWorkbenchContent",
			func(_ *Service, _ context.Context, _ int64, _ workbench_mod.WorkbenchDraft, _, _, mobileWide string, _ int64) error {
				upsertCalled = true
				return nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64) (*workbench_mod.DaoWorkbench, error) {
				return &workbench_mod.DaoWorkbench{
					Id:                 7403,
					WorkbenchId:        7403,
					Status:             workbench_mod.WorkbenchStatusActive,
					WorkbenchDimension: workbench_mod.WorkbenchDimensionCompany,
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetLatestApplicationByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64) (*workbench_mod.DaoWorkbenchReleaseApplication, error) {
				return &workbench_mod.DaoWorkbenchReleaseApplication{
					Id:          9903,
					WorkbenchId: 7403,
					Status:      workbench_mod.WorkbenchReleaseApplicationStatusApproved,
				}, nil
			})

		err := svc.AuditCustomWorkbenchReleaseApplication(context.Background(), 1, 2, 7403, &workbench_mod.RequestUpdateCustomWorkbenchReleaseApplication{
			Action: workbench_mod.WorkbenchApplicationAuditActionReject,
		})
		So(err, ShouldEqual, ErrWorkbenchApplicationHandled)
		So(upsertCalled, ShouldBeFalse)
	})

	Convey("Rejected + reject should return nil without formal write or notify", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()
		stubEnsureCanAuditPass()

		svc := &Service{
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
		}
		upsertCalled := false
		notifyCalled := 0
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "notifyWorkbenchApplicationHandled",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ string, _ *workbench_mod.DaoWorkbench, _ *workbench_mod.DaoWorkbenchReleaseApplication) {
				notifyCalled++
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64) (*workbench_mod.DaoWorkbench, error) {
				return &workbench_mod.DaoWorkbench{
					Id:                 7404,
					WorkbenchId:        7404,
					Status:             workbench_mod.WorkbenchStatusActive,
					WorkbenchDimension: workbench_mod.WorkbenchDimensionCompany,
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetLatestApplicationByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64) (*workbench_mod.DaoWorkbenchReleaseApplication, error) {
				return &workbench_mod.DaoWorkbenchReleaseApplication{
					Id:          9904,
					WorkbenchId: 7404,
					Status:      workbench_mod.WorkbenchReleaseApplicationStatusRejected,
					Reason:      "no",
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "upsertCustomWorkbenchContent",
			func(_ *Service, _ context.Context, _ int64, _ workbench_mod.WorkbenchDraft, _, _, mobileWide string, _ int64) error {
				upsertCalled = true
				return nil
			})

		err := svc.AuditCustomWorkbenchReleaseApplication(context.Background(), 1, 2, 7404, &workbench_mod.RequestUpdateCustomWorkbenchReleaseApplication{
			Action: workbench_mod.WorkbenchApplicationAuditActionReject,
		})
		So(err, ShouldBeNil)
		So(upsertCalled, ShouldBeFalse)
		So(notifyCalled, ShouldEqual, 0)
	})

	Convey("Rejected + pass should return already handled", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()
		stubEnsureCanAuditPass()

		svc := &Service{
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
		}
		upsertCalled := false
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "upsertCustomWorkbenchContent",
			func(_ *Service, _ context.Context, _ int64, _ workbench_mod.WorkbenchDraft, _, _, mobileWide string, _ int64) error {
				upsertCalled = true
				return nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64) (*workbench_mod.DaoWorkbench, error) {
				return &workbench_mod.DaoWorkbench{
					Id:                 7405,
					WorkbenchId:        7405,
					Status:             workbench_mod.WorkbenchStatusActive,
					WorkbenchDimension: workbench_mod.WorkbenchDimensionCompany,
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetLatestApplicationByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64) (*workbench_mod.DaoWorkbenchReleaseApplication, error) {
				return &workbench_mod.DaoWorkbenchReleaseApplication{
					Id:          9905,
					WorkbenchId: 7405,
					Status:      workbench_mod.WorkbenchReleaseApplicationStatusRejected,
				}, nil
			})

		err := svc.AuditCustomWorkbenchReleaseApplication(context.Background(), 1, 2, 7405, &workbench_mod.RequestUpdateCustomWorkbenchReleaseApplication{
			Action: workbench_mod.WorkbenchApplicationAuditActionPass,
		})
		So(err, ShouldEqual, ErrWorkbenchApplicationHandled)
		So(upsertCalled, ShouldBeFalse)
	})

	Convey("HandleWorkbenchApplication Approved + pass should compensate formal write", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()
		oldExchange := global.Exchange
		global.Exchange = statexchange.NewStatExchange()
		defer func() { global.Exchange = oldExchange }()

		svc := &Service{
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
		}
		upsertCalled := false
		notifyCalled := 0
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "notifyWorkbenchApplicationHandled",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ string, _ *workbench_mod.DaoWorkbench, _ *workbench_mod.DaoWorkbenchReleaseApplication) {
				notifyCalled++
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetApplicationByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64) (*workbench_mod.DaoWorkbenchReleaseApplication, error) {
				return &workbench_mod.DaoWorkbenchReleaseApplication{
					Id:          9906,
					WorkbenchId: 7406,
					Status:      workbench_mod.WorkbenchReleaseApplicationStatusApproved,
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64) (*workbench_mod.DaoWorkbench, error) {
				return &workbench_mod.DaoWorkbench{
					Id:                 7406,
					WorkbenchId:        7406,
					Status:             workbench_mod.WorkbenchStatusActive,
					WorkbenchDimension: workbench_mod.WorkbenchDimensionCompany,
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchContentByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64, _ workbench_mod.WorkbenchDraft) (*workbench_mod.DaoWorkbenchContent, error) {
				return &workbench_mod.DaoWorkbenchContent{
					WorkbenchId:   7406,
					PcContent:     `{"type":"Root"}`,
					MobileContent: `{"type":"Root"}`,
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "upsertCustomWorkbenchContent",
			func(_ *Service, _ context.Context, _ int64, _ workbench_mod.WorkbenchDraft, _, _, mobileWide string, _ int64) error {
				upsertCalled = true
				return nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "UpdateCustomWorkbenchUtime",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64, _ int64) error {
				return nil
			})

		err := svc.HandleWorkbenchApplication(context.Background(), 1, 2, 9906, "pass", "")
		So(err, ShouldBeNil)
		So(upsertCalled, ShouldBeTrue)
		So(notifyCalled, ShouldEqual, 0)
	})

	Convey("HandleWorkbenchApplication Approved + reject should return ErrApplyAlreadyHandled", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetApplicationByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64) (*workbench_mod.DaoWorkbenchReleaseApplication, error) {
				return &workbench_mod.DaoWorkbenchReleaseApplication{
					Id:          9907,
					WorkbenchId: 7407,
					Status:      workbench_mod.WorkbenchReleaseApplicationStatusApproved,
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64) (*workbench_mod.DaoWorkbench, error) {
				return &workbench_mod.DaoWorkbench{
					Id:                 7407,
					WorkbenchId:        7407,
					Status:             workbench_mod.WorkbenchStatusActive,
					WorkbenchDimension: workbench_mod.WorkbenchDimensionCompany,
				}, nil
			})

		err := svc.HandleWorkbenchApplication(context.Background(), 1, 2, 9907, "reject", "")
		So(err, ShouldEqual, admin.ErrApplyAlreadyHandled)
	})

	Convey("HandleWorkbenchApplication Pending should continue to Audit", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
		}
		auditCalled := false
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetApplicationByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64) (*workbench_mod.DaoWorkbenchReleaseApplication, error) {
				return &workbench_mod.DaoWorkbenchReleaseApplication{
					Id:          9908,
					WorkbenchId: 7408,
					Status:      workbench_mod.WorkbenchReleaseApplicationStatusPending,
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "AuditCustomWorkbenchReleaseApplication",
			func(_ *Service, _ context.Context, compId, operatorId, workbenchId int64, args *workbench_mod.RequestUpdateCustomWorkbenchReleaseApplication) error {
				auditCalled = true
				So(compId, ShouldEqual, int64(1))
				So(operatorId, ShouldEqual, int64(2))
				So(workbenchId, ShouldEqual, int64(7408))
				So(args.Action, ShouldEqual, workbench_mod.WorkbenchApplicationAuditActionPass)
				return nil
			})

		err := svc.HandleWorkbenchApplication(context.Background(), 1, 2, 9908, "pass", "")
		So(err, ShouldBeNil)
		So(auditCalled, ShouldBeTrue)
	})

	Convey("个人台 Approved + pass 补偿写 formal 但不写审计日志", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()
		oldExchange := global.Exchange
		global.Exchange = statexchange.NewStatExchange()
		defer func() { global.Exchange = oldExchange }()

		identitySvc := &rpc.IdentityRepoImpl{}
		svc := &Service{
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
			identity:     identitySvc,
		}
		upsertCalled := false
		auditLogCalled := 0
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64) (*workbench_mod.DaoWorkbench, error) {
				return &workbench_mod.DaoWorkbench{
					Id:                 7409,
					WorkbenchId:        7409,
					Name:               "个人工作台",
					Status:             workbench_mod.WorkbenchStatusActive,
					WorkbenchDimension: workbench_mod.WorkbenchDimensionUser,
					CreatorID:          9,
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetLatestApplicationByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64) (*workbench_mod.DaoWorkbenchReleaseApplication, error) {
				return &workbench_mod.DaoWorkbenchReleaseApplication{
					Id:          9909,
					WorkbenchId: 7409,
					Status:      workbench_mod.WorkbenchReleaseApplicationStatusApproved,
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchContentByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64, _ workbench_mod.WorkbenchDraft) (*workbench_mod.DaoWorkbenchContent, error) {
				return &workbench_mod.DaoWorkbenchContent{
					WorkbenchId:   7409,
					PcContent:     `{"type":"Root"}`,
					MobileContent: `{"type":"Root"}`,
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "upsertCustomWorkbenchContent",
			func(_ *Service, _ context.Context, _ int64, _ workbench_mod.WorkbenchDraft, _, _, mobileWide string, _ int64) error {
				upsertCalled = true
				return nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "UpdateCustomWorkbenchUtime",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64, _ int64) error {
				return nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(identitySvc), "AddAuditLog",
			func(_ *rpc.IdentityRepoImpl, _ context.Context, _ int64, _ int64, _ wpsplus_mod.LogEventEntity) error {
				auditLogCalled++
				return nil
			})

		err := svc.AuditCustomWorkbenchReleaseApplication(context.Background(), 1, 2, 7409, &workbench_mod.RequestUpdateCustomWorkbenchReleaseApplication{
			Action: workbench_mod.WorkbenchApplicationAuditActionPass,
		})
		So(err, ShouldBeNil)
		So(upsertCalled, ShouldBeTrue)
		So(auditLogCalled, ShouldEqual, 0)
	})

	Convey("个人台 Rejected + reject 不写 formal 也不写审计日志", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		identitySvc := &rpc.IdentityRepoImpl{}
		svc := &Service{
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
			identity:     identitySvc,
		}
		upsertCalled := false
		auditLogCalled := 0
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64) (*workbench_mod.DaoWorkbench, error) {
				return &workbench_mod.DaoWorkbench{
					Id:                 7410,
					WorkbenchId:        7410,
					Status:             workbench_mod.WorkbenchStatusActive,
					WorkbenchDimension: workbench_mod.WorkbenchDimensionUser,
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetLatestApplicationByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64) (*workbench_mod.DaoWorkbenchReleaseApplication, error) {
				return &workbench_mod.DaoWorkbenchReleaseApplication{
					Id:          9910,
					WorkbenchId: 7410,
					Status:      workbench_mod.WorkbenchReleaseApplicationStatusRejected,
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "upsertCustomWorkbenchContent",
			func(_ *Service, _ context.Context, _ int64, _ workbench_mod.WorkbenchDraft, _, _, mobileWide string, _ int64) error {
				upsertCalled = true
				return nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(identitySvc), "AddAuditLog",
			func(_ *rpc.IdentityRepoImpl, _ context.Context, _ int64, _ int64, _ wpsplus_mod.LogEventEntity) error {
				auditLogCalled++
				return nil
			})

		err := svc.AuditCustomWorkbenchReleaseApplication(context.Background(), 1, 2, 7410, &workbench_mod.RequestUpdateCustomWorkbenchReleaseApplication{
			Action: workbench_mod.WorkbenchApplicationAuditActionReject,
		})
		So(err, ShouldBeNil)
		So(upsertCalled, ShouldBeFalse)
		So(auditLogCalled, ShouldEqual, 0)
	})
}

func TestNormalizeEncodedEntryPlaceholders(t *testing.T) {
	Convey("decode over-encoded $entry placeholders in setting_url", t, func() {
		in := `{"block_props":{"setting_url":"$entry%28woa-open%29$/workspace/banner/51626057?client=pc"}}`
		out := normalizeEncodedEntryPlaceholders(in)
		So(out, ShouldContainSubstring, `$entry(woa-open)$/workspace/banner/51626057`)
		So(out, ShouldNotContainSubstring, `$entry%28woa-open%29$`)
	})

	Convey("leave already-correct entry placeholder unchanged", t, func() {
		in := `{"setting_url":"$entry(woa-open)$/workspace/banner/1"}`
		So(normalizeEncodedEntryPlaceholders(in), ShouldEqual, in)
	})

	Convey("empty content stays empty", t, func() {
		So(normalizeEncodedEntryPlaceholders(""), ShouldEqual, "")
	})
}

func TestService_GetCustomWorkbenchForEditor_WorkbenchDimension(t *testing.T) {
	Convey("should return company workbench_dimension in info response", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()
		oldConf := conf.Conf
		conf.Conf = &conf.Config{
			WorkbenchBlockConfig: &conf.WorkbenchBlockConfig{
				BaseVersionList: []string{"v1"},
			},
		}
		defer func() { conf.Conf = oldConf }()

		svc := &Service{
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
			setting:      &rpc.WorkspaceSettingRepoImpl{},
		}

		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GetCustomWorkbenchByIDWithI18n",
			func(_ *Service, _ context.Context, _ int64) (*workbench_mod.DaoWorkbench, error) {
				return &workbench_mod.DaoWorkbench{
					Id:                 5001,
					WorkbenchId:        5001,
					CompId:             100,
					Name:               "企业工作台",
					Status:             workbench_mod.WorkbenchStatusActive,
					WorkbenchDimension: workbench_mod.WorkbenchDimensionCompany,
					CreatorID:          0,
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "GetUserWorkspaceSwitch",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, compId int64) (bool, error) {
				So(compId, ShouldEqual, int64(100))
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchContentByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64, isDraft workbench_mod.WorkbenchDraft) (*workbench_mod.DaoWorkbenchContent, error) {
				return &workbench_mod.DaoWorkbenchContent{
					WorkbenchId:   5001,
					PcContent:     "{}",
					MobileContent: "{}",
					IsDraft:       isDraft,
					Utime:         123,
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetLatestApplicationByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64) (*workbench_mod.DaoWorkbenchReleaseApplication, error) {
				return nil, model.ErrNoRows
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "overWriteI18nData",
			func(_ *Service, _ context.Context, _ int64, content string) (string, error) {
				return content, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GetBlockPackages",
			func(_ *Service, _ context.Context, pcContent, mobileContent string, _ int64, _ map[workbench_mod.BlockStatus]struct{}, _ []workbench_mod.BlockVersionStatus, _ string, _ workbench_mod.Platform) (string, string, []*workbench_mod.BlockPackagesRespForWorkbench, error) {
				return pcContent, mobileContent, nil, nil
			})

		resp, err := svc.GetCustomWorkbenchForEditor(context.Background(), 5001, 10001)
		So(err, ShouldBeNil)
		So(resp, ShouldNotBeNil)
		So(resp.WorkbenchDimension, ShouldEqual, workbench_mod.WorkbenchDimensionCompany)
		So(resp.UserWorkbenchEnabled, ShouldBeTrue)
		So(resp.Content, ShouldNotBeNil)
		So(resp.Content.IsInitialized, ShouldBeNil)
	})

	Convey("should return user workbench_dimension in info response", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()
		oldConf := conf.Conf
		conf.Conf = &conf.Config{
			WorkbenchBlockConfig: &conf.WorkbenchBlockConfig{
				BaseVersionList: []string{"v1"},
			},
		}
		defer func() { conf.Conf = oldConf }()

		svc := &Service{
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
			setting:      &rpc.WorkspaceSettingRepoImpl{},
		}

		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GetCustomWorkbenchByIDWithI18n",
			func(_ *Service, _ context.Context, _ int64) (*workbench_mod.DaoWorkbench, error) {
				return &workbench_mod.DaoWorkbench{
					Id:                 5002,
					WorkbenchId:        5002,
					CompId:             100,
					Name:               "个人工作台",
					Status:             workbench_mod.WorkbenchStatusActive,
					WorkbenchDimension: workbench_mod.WorkbenchDimensionUser,
					CreatorID:          0,
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "GetUserWorkspaceSwitch",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, compId int64) (bool, error) {
				So(compId, ShouldEqual, int64(100))
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchContentByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64, isDraft workbench_mod.WorkbenchDraft) (*workbench_mod.DaoWorkbenchContent, error) {
				return &workbench_mod.DaoWorkbenchContent{
					WorkbenchId:   5002,
					PcContent:     "{}",
					MobileContent: "{}",
					IsDraft:       isDraft,
					Utime:         456,
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetLatestApplicationByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64) (*workbench_mod.DaoWorkbenchReleaseApplication, error) {
				return nil, model.ErrNoRows
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "overWriteI18nData",
			func(_ *Service, _ context.Context, _ int64, content string) (string, error) {
				return content, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GetBlockPackages",
			func(_ *Service, _ context.Context, pcContent, mobileContent string, _ int64, _ map[workbench_mod.BlockStatus]struct{}, _ []workbench_mod.BlockVersionStatus, _ string, _ workbench_mod.Platform) (string, string, []*workbench_mod.BlockPackagesRespForWorkbench, error) {
				return pcContent, mobileContent, nil, nil
			})

		resp, err := svc.GetCustomWorkbenchForEditor(context.Background(), 5002, 10002)
		So(err, ShouldBeNil)
		So(resp, ShouldNotBeNil)
		So(resp.WorkbenchDimension, ShouldEqual, workbench_mod.WorkbenchDimensionUser)
		So(resp.UserWorkbenchEnabled, ShouldBeTrue)
		So(resp.Content, ShouldNotBeNil)
		So(resp.Content.IsInitialized, ShouldNotBeNil)
		So(*resp.Content.IsInitialized, ShouldBeTrue)
	})

	Convey("should return default content and false initialization for user workbench without content", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()
		oldConf := conf.Conf
		conf.Conf = &conf.Config{
			WorkbenchBlockConfig: &conf.WorkbenchBlockConfig{
				BaseVersionList: []string{"v1"},
			},
		}
		defer func() { conf.Conf = oldConf }()

		svc := &Service{
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
			setting:      &rpc.WorkspaceSettingRepoImpl{},
		}

		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GetCustomWorkbenchByIDWithI18n",
			func(_ *Service, _ context.Context, _ int64) (*workbench_mod.DaoWorkbench, error) {
				return &workbench_mod.DaoWorkbench{
					Id:                 5003,
					WorkbenchId:        5003,
					CompId:             100,
					Name:               "个人工作台",
					Status:             workbench_mod.WorkbenchStatusActive,
					WorkbenchDimension: workbench_mod.WorkbenchDimensionUser,
					CreatorID:          0,
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "GetUserWorkspaceSwitch",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchContentByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64, _ workbench_mod.WorkbenchDraft) (*workbench_mod.DaoWorkbenchContent, error) {
				return nil, model.ErrNoRows
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetLatestApplicationByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64) (*workbench_mod.DaoWorkbenchReleaseApplication, error) {
				return nil, model.ErrNoRows
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "overWriteI18nData",
			func(_ *Service, _ context.Context, _ int64, content string) (string, error) {
				return content, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GetBlockPackages",
			func(_ *Service, _ context.Context, pcContent, mobileContent string, _ int64, _ map[workbench_mod.BlockStatus]struct{}, _ []workbench_mod.BlockVersionStatus, _ string, _ workbench_mod.Platform) (string, string, []*workbench_mod.BlockPackagesRespForWorkbench, error) {
				return pcContent, mobileContent, nil, nil
			})

		resp, err := svc.GetCustomWorkbenchForEditor(context.Background(), 5003, 10003)
		So(err, ShouldBeNil)
		So(resp, ShouldNotBeNil)
		So(resp.WorkbenchDimension, ShouldEqual, workbench_mod.WorkbenchDimensionUser)
		So(resp.UserWorkbenchEnabled, ShouldBeTrue)
		So(resp.Content, ShouldNotBeNil)
		So(resp.Content.IsInitialized, ShouldNotBeNil)
		So(*resp.Content.IsInitialized, ShouldBeFalse)
	})

	Convey("should return user_workbench_enabled=false when enterprise switch is off", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()
		oldConf := conf.Conf
		conf.Conf = &conf.Config{
			WorkbenchBlockConfig: &conf.WorkbenchBlockConfig{
				BaseVersionList: []string{"v1"},
			},
		}
		defer func() { conf.Conf = oldConf }()

		svc := &Service{
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
			setting:      &rpc.WorkspaceSettingRepoImpl{},
		}

		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GetCustomWorkbenchByIDWithI18n",
			func(_ *Service, _ context.Context, _ int64) (*workbench_mod.DaoWorkbench, error) {
				return &workbench_mod.DaoWorkbench{
					Id:                 5004,
					WorkbenchId:        5004,
					CompId:             100,
					Name:               "个人工作台",
					Status:             workbench_mod.WorkbenchStatusActive,
					WorkbenchDimension: workbench_mod.WorkbenchDimensionUser,
					CreatorID:          0,
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "GetUserWorkspaceSwitch",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return false, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchContentByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64, isDraft workbench_mod.WorkbenchDraft) (*workbench_mod.DaoWorkbenchContent, error) {
				return &workbench_mod.DaoWorkbenchContent{
					WorkbenchId:   5004,
					PcContent:     "{}",
					MobileContent: "{}",
					IsDraft:       isDraft,
					Utime:         456,
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetLatestApplicationByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64) (*workbench_mod.DaoWorkbenchReleaseApplication, error) {
				return nil, model.ErrNoRows
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "overWriteI18nData",
			func(_ *Service, _ context.Context, _ int64, content string) (string, error) {
				return content, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GetBlockPackages",
			func(_ *Service, _ context.Context, pcContent, mobileContent string, _ int64, _ map[workbench_mod.BlockStatus]struct{}, _ []workbench_mod.BlockVersionStatus, _ string, _ workbench_mod.Platform) (string, string, []*workbench_mod.BlockPackagesRespForWorkbench, error) {
				return pcContent, mobileContent, nil, nil
			})

		resp, err := svc.GetCustomWorkbenchForEditor(context.Background(), 5004, 10004)
		So(err, ShouldBeNil)
		So(resp, ShouldNotBeNil)
		So(resp.UserWorkbenchEnabled, ShouldBeFalse)
	})

	Convey("user workbench with pending application should heal and return approved status", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()
		oldConf := conf.Conf
		conf.Conf = &conf.Config{
			WorkbenchBlockConfig: &conf.WorkbenchBlockConfig{
				BaseVersionList: []string{"v1"},
			},
		}
		defer func() { conf.Conf = oldConf }()

		svc := &Service{
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
			setting:      &rpc.WorkspaceSettingRepoImpl{},
		}

		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GetCustomWorkbenchByIDWithI18n",
			func(_ *Service, _ context.Context, _ int64) (*workbench_mod.DaoWorkbench, error) {
				return &workbench_mod.DaoWorkbench{
					Id:                 5005,
					WorkbenchId:        5005,
					CompId:             7001,
					Name:               "个人工作台",
					Status:             workbench_mod.WorkbenchStatusActive,
					WorkbenchDimension: workbench_mod.WorkbenchDimensionUser,
					CreatorID:          0,
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "GetUserWorkspaceSwitch",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchContentByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64, isDraft workbench_mod.WorkbenchDraft) (*workbench_mod.DaoWorkbenchContent, error) {
				return &workbench_mod.DaoWorkbenchContent{
					WorkbenchId:   5005,
					PcContent:     "{}",
					MobileContent: "{}",
					IsDraft:       isDraft,
					Utime:         789,
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetLatestApplicationByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64) (*workbench_mod.DaoWorkbenchReleaseApplication, error) {
				return &workbench_mod.DaoWorkbenchReleaseApplication{
					Id:          91001,
					WorkbenchId: 5005,
					Status:      workbench_mod.WorkbenchReleaseApplicationStatusPending,
				}, nil
			})
		auditCalled := false
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "AuditCustomWorkbenchReleaseApplication",
			func(_ *Service, _ context.Context, compId int64, uid int64, wid int64, args *workbench_mod.RequestUpdateCustomWorkbenchReleaseApplication) error {
				auditCalled = true
				So(compId, ShouldEqual, int64(7001))
				So(uid, ShouldEqual, int64(10005))
				So(wid, ShouldEqual, int64(5005))
				So(args.Action, ShouldEqual, workbench_mod.WorkbenchApplicationAuditActionPass)
				return nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "overWriteI18nData",
			func(_ *Service, _ context.Context, _ int64, content string) (string, error) {
				return content, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GetBlockPackages",
			func(_ *Service, _ context.Context, pcContent, mobileContent string, _ int64, _ map[workbench_mod.BlockStatus]struct{}, _ []workbench_mod.BlockVersionStatus, _ string, _ workbench_mod.Platform) (string, string, []*workbench_mod.BlockPackagesRespForWorkbench, error) {
				return pcContent, mobileContent, nil, nil
			})

		resp, err := svc.GetCustomWorkbenchForEditor(context.Background(), 5005, 10005)
		So(err, ShouldBeNil)
		So(resp, ShouldNotBeNil)
		So(auditCalled, ShouldBeTrue)
		So(resp.UserWorkbenchEnabled, ShouldBeTrue)
		So(resp.Application, ShouldNotBeNil)
		So(resp.Application.Id, ShouldEqual, int64(91001))
		So(resp.Application.Status, ShouldEqual, workbench_mod.WorkbenchReleaseApplicationStatusApproved)
	})
}

func TestService_UserWorkbenchEnterpriseSwitchOff_ErrWorkbenchNotActive(t *testing.T) {
	Convey("IsWorkbenchMember returns ErrWorkbenchNotActive when enterprise user-workspace switch is off", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
			setting:      &rpc.WorkspaceSettingRepoImpl{},
		}

		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, workbenchId int64) (*workbench_mod.DaoWorkbench, error) {
				So(workbenchId, ShouldEqual, int64(9001))
				return &workbench_mod.DaoWorkbench{
					Id:                 9001,
					WorkbenchId:        9001,
					CompId:             100,
					Status:             workbench_mod.WorkbenchStatusActive,
					WorkbenchDimension: workbench_mod.WorkbenchDimensionUser,
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "GetUserWorkspaceSwitch",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, compId int64) (bool, error) {
				So(compId, ShouldEqual, int64(100))
				return false, nil
			})

		ok, err := svc.IsWorkbenchMember(context.Background(), 100, 200, 9001)
		So(ok, ShouldBeFalse)
		So(err, ShouldEqual, ErrWorkbenchNotActive)
	})

	Convey("IsWorkbenchAdmin returns ErrWorkbenchNotActive when enterprise user-workspace switch is off", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
			setting:      &rpc.WorkspaceSettingRepoImpl{},
		}

		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, workbenchId int64) (*workbench_mod.DaoWorkbench, error) {
				So(workbenchId, ShouldEqual, int64(9002))
				return &workbench_mod.DaoWorkbench{
					Id:                 9002,
					WorkbenchId:        9002,
					CompId:             100,
					Status:             workbench_mod.WorkbenchStatusActive,
					WorkbenchDimension: workbench_mod.WorkbenchDimensionUser,
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "GetUserWorkspaceSwitch",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return false, nil
			})

		ok, err := svc.IsWorkbenchAdmin(context.Background(), 100, 200, 9002)
		So(ok, ShouldBeFalse)
		So(err, ShouldEqual, ErrWorkbenchNotActive)
	})

	Convey("IsWorkbenchAdmin returns true when user has woa_work_platform_customize permission", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		const (
			compID      = int64(677112882)
			userID      = int64(100070675343)
			workbenchID = int64(2270613)
		)

		svc := &Service{
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
			identity:     &rpc.IdentityRepoImpl{},
			setting:      &rpc.WorkspaceSettingRepoImpl{},
		}

		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, workbenchId int64) (*workbench_mod.DaoWorkbench, error) {
				So(workbenchId, ShouldEqual, workbenchID)
				return &workbench_mod.DaoWorkbench{
					Id:                 workbenchID,
					WorkbenchId:        workbenchID,
					CompId:             compID,
					Status:             workbench_mod.WorkbenchStatusActive,
					WorkbenchDimension: workbench_mod.WorkbenchDimensionCompany,
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchMembersByUserID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64, _ []int64, _ workbench_mod.WorkbenchMemberType) ([]*workbench_mod.DaoWorkbenchMember, error) {
				return nil, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchMembersByRole",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64, _ workbench_mod.WorkbenchMemberRole) ([]*workbench_mod.DaoWorkbenchMember, error) {
				return nil, nil
			})
		// 非 super admin：canOperateWorkbenchByOwningDepartment 走 getAdminScopeWithChildrenDepts 分支
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.IdentityRepoImpl{}), "CompanySuperAdminID",
			func(_ *rpc.IdentityRepoImpl, _ context.Context, _ int64) (int64, error) {
				return 1, nil
			})
		// 企业级 owning=0：须 isAll（全企业数据域）才算有管理权限
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getAdminScopeWithChildrenDepts",
			func(_ *Service, _ context.Context, _ string, _, _ int64, _ string) (map[int64]struct{}, bool, error) {
				return nil, true, nil
			})

		ok, err := svc.IsWorkbenchAdmin(context.Background(), compID, userID, workbenchID)
		So(err, ShouldBeNil)
		So(ok, ShouldBeTrue)
	})

	Convey("IsWorkbenchAdmin returns false when user only has woa_work_platform_default permission", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		const (
			compID      = int64(677112882)
			userID      = int64(100070675343)
			workbenchID = int64(2270613)
		)

		svc := &Service{
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
			identity:     &rpc.IdentityRepoImpl{},
			setting:      &rpc.WorkspaceSettingRepoImpl{},
		}

		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64) (*workbench_mod.DaoWorkbench, error) {
				return &workbench_mod.DaoWorkbench{
					Id:                 workbenchID,
					WorkbenchId:        workbenchID,
					CompId:             compID,
					Status:             workbench_mod.WorkbenchStatusActive,
					WorkbenchDimension: workbench_mod.WorkbenchDimensionCompany,
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchMembersByUserID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64, _ []int64, _ workbench_mod.WorkbenchMemberType) ([]*workbench_mod.DaoWorkbenchMember, error) {
				return nil, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchMembersByRole",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64, _ workbench_mod.WorkbenchMemberRole) ([]*workbench_mod.DaoWorkbenchMember, error) {
				return nil, nil
			})
		// 非 super admin：canOperateWorkbenchByOwningDepartment 走 getAdminScopeWithChildrenDepts 分支
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.IdentityRepoImpl{}), "CompanySuperAdminID",
			func(_ *rpc.IdentityRepoImpl, _ context.Context, _ int64) (int64, error) {
				return 1, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getAdminScopeWithChildrenDepts",
			func(_ *Service, _ context.Context, _ string, _, _ int64, _ string) (map[int64]struct{}, bool, error) {
				return map[int64]struct{}{}, false, nil
			})

		ok, err := svc.IsWorkbenchAdmin(context.Background(), compID, userID, workbenchID)
		So(err, ShouldBeNil)
		So(ok, ShouldBeFalse)
	})

	Convey("CheckWorkbenchComp returns ErrWorkbenchNotActive when enterprise user-workspace switch is off", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
			setting:      &rpc.WorkspaceSettingRepoImpl{},
		}

		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, workbenchId int64) (*workbench_mod.DaoWorkbench, error) {
				So(workbenchId, ShouldEqual, int64(9003))
				return &workbench_mod.DaoWorkbench{
					Id:                 9003,
					WorkbenchId:        9003,
					CompId:             100,
					Status:             workbench_mod.WorkbenchStatusActive,
					WorkbenchDimension: workbench_mod.WorkbenchDimensionUser,
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "GetUserWorkspaceSwitch",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return false, nil
			})

		err := svc.CheckWorkbenchComp(context.Background(), 100, 9003)
		So(err, ShouldEqual, ErrWorkbenchNotActive)
	})

	Convey("CheckWorkbenchComp allows soft-deleted company workbench for hard-delete middleware", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
		}

		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, workbenchId int64) (*workbench_mod.DaoWorkbench, error) {
				So(workbenchId, ShouldEqual, int64(9004))
				return &workbench_mod.DaoWorkbench{
					WorkbenchId:        9004,
					CompId:             100,
					Status:             workbench_mod.WorkbenchStatusDeleted,
					WorkbenchDimension: workbench_mod.WorkbenchDimensionCompany,
				}, nil
			})

		err := svc.CheckWorkbenchComp(context.Background(), 100, 9004)
		So(err, ShouldBeNil)
	})
}

func TestService_SetWorkbenchUserSetting_RejectHideAllWorkbenches(t *testing.T) {
	Convey("should reject setting when all workbenches are hidden", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			setting: &rpc.WorkspaceSettingRepoImpl{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "GetUserWorkspaceSwitch",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return false, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "queryWorkbenchSortSetting",
			func(_ *Service, _ context.Context, _ int64) (*settingv3.WorkbenchSortSetting, error) {
				return &settingv3.WorkbenchSortSetting{}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getUserWorkbenchOrders",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device, _ *settingv3.WorkbenchSortSetting) ([]*workbench_mod.WorkbenchItem, map[int64]bool, map[int64]string, error) {
				return []*workbench_mod.WorkbenchItem{
						{ID: 1101, Name: "企业工作台", IsHidden: workbench_mod.WorkbenchVisibleShow},
					},
					map[int64]bool{},
					map[int64]string{1101: workbench_mod.WorkbenchDimensionCompany},
					nil
			})

		getUserWorkbenchIDCalled := false
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getOrCreateUserWorkbenchID",
			func(_ *Service, _ context.Context, _ int64, _ int64) (int64, error) {
				getUserWorkbenchIDCalled = true
				return 0, nil
			})

		args := &workbench_mod.RequestUpdateWorkbenchUserSetting{
			UserWorkbenchVisible:    ptrBool(false),
			DefaultWorkbenchVisible: ptrBool(false),
			Orders: []workbench_mod.WorkbenchsOrder{
				{Id: 1101, IsHidden: true},
			},
		}
		err := svc.SetWorkbenchUserSetting(context.Background(), 1, 2, args, &pkg.Device{Platform: "pc"})
		So(err, ShouldNotBeNil)
		So(err.Error(), ShouldContainSubstring, "至少保留一个可见工作台")
		So(getUserWorkbenchIDCalled, ShouldBeFalse)
	})

	Convey("should allow when user workspace on and only personal workbench stays visible", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			setting: &rpc.WorkspaceSettingRepoImpl{},
			cache:   &customWorkbenchCache{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "GetUserWorkspaceSwitch",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "queryWorkbenchSortSetting",
			func(_ *Service, _ context.Context, _ int64) (*settingv3.WorkbenchSortSetting, error) {
				return &settingv3.WorkbenchSortSetting{}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getUserWorkbenchOrders",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device, _ *settingv3.WorkbenchSortSetting) ([]*workbench_mod.WorkbenchItem, map[int64]bool, map[int64]string, error) {
				return []*workbench_mod.WorkbenchItem{
						{ID: 1101, Name: "企业工作台", IsHidden: workbench_mod.WorkbenchVisibleHidden},
						{ID: 8801, Name: "成员工作台", IsHidden: workbench_mod.WorkbenchVisibleHidden},
					},
					map[int64]bool{},
					map[int64]string{
						1101: workbench_mod.WorkbenchDimensionCompany,
						8801: workbench_mod.WorkbenchDimensionUser,
					},
					nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "batchUserWorkbenchInitializedSet",
			func(_ *Service, _ context.Context, ids []int64) (map[int64]struct{}, error) {
				out := make(map[int64]struct{}, len(ids))
				for _, id := range ids {
					if id == 8801 {
						out[id] = struct{}{}
					}
				}
				return out, nil
			})

		getUserWorkbenchIDCalled := false
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getOrCreateUserWorkbenchID",
			func(_ *Service, _ context.Context, _ int64, _ int64) (int64, error) {
				getUserWorkbenchIDCalled = true
				return 8801, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "setWorkbenchVisibility",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ int64, _ bool) error {
				return nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "updateUserWorkbenchNameByPreference",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ string) error {
				return nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&customWorkbenchCache{}), "DelWorkbenchOrderCacheFixedTypes",
			func(_ *customWorkbenchCache, _ context.Context, _ int64, _ int64) error {
				return nil
			})

		args := &workbench_mod.RequestUpdateWorkbenchUserSetting{
			UserWorkbenchVisible:    ptrBool(true),
			DefaultWorkbenchVisible: ptrBool(false),
		}
		err := svc.SetWorkbenchUserSetting(context.Background(), 1, 2, args, &pkg.Device{Platform: "pc"})
		So(err, ShouldBeNil)
		So(getUserWorkbenchIDCalled, ShouldBeTrue)
	})

	Convey("should reject when user workspace off but user asks personal visible while company all hidden", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			setting: &rpc.WorkspaceSettingRepoImpl{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "GetUserWorkspaceSwitch",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return false, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "queryWorkbenchSortSetting",
			func(_ *Service, _ context.Context, _ int64) (*settingv3.WorkbenchSortSetting, error) {
				return &settingv3.WorkbenchSortSetting{}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getUserWorkbenchOrders",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device, _ *settingv3.WorkbenchSortSetting) ([]*workbench_mod.WorkbenchItem, map[int64]bool, map[int64]string, error) {
				return []*workbench_mod.WorkbenchItem{
						{ID: 1101, Name: "企业工作台", IsHidden: workbench_mod.WorkbenchVisibleHidden},
					},
					map[int64]bool{},
					map[int64]string{1101: workbench_mod.WorkbenchDimensionCompany},
					nil
			})

		getUserWorkbenchIDCalled := false
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getOrCreateUserWorkbenchID",
			func(_ *Service, _ context.Context, _ int64, _ int64) (int64, error) {
				getUserWorkbenchIDCalled = true
				return 0, nil
			})

		args := &workbench_mod.RequestUpdateWorkbenchUserSetting{
			UserWorkbenchVisible:    ptrBool(true),
			DefaultWorkbenchVisible: ptrBool(false),
		}
		err := svc.SetWorkbenchUserSetting(context.Background(), 1, 2, args, &pkg.Device{Platform: "pc"})
		So(err, ShouldNotBeNil)
		So(err.Error(), ShouldContainSubstring, "至少保留一个可见工作台")
		So(getUserWorkbenchIDCalled, ShouldBeFalse)
	})
}

func TestService_ensureAtLeastOneWorkbenchVisible(t *testing.T) {
	Convey("should allow when default is hidden but one company workbench is visible", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			setting: &rpc.WorkspaceSettingRepoImpl{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "GetUserWorkspaceSwitch",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return false, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "queryWorkbenchSortSetting",
			func(_ *Service, _ context.Context, _ int64) (*settingv3.WorkbenchSortSetting, error) {
				return &settingv3.WorkbenchSortSetting{}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getUserWorkbenchOrders",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device, _ *settingv3.WorkbenchSortSetting) ([]*workbench_mod.WorkbenchItem, map[int64]bool, map[int64]string, error) {
				return []*workbench_mod.WorkbenchItem{
						{ID: 1201, Name: "企业工作台A", IsHidden: workbench_mod.WorkbenchVisibleShow},
						{ID: 2201, Name: "个人工作台", IsHidden: workbench_mod.WorkbenchVisibleShow},
					},
					map[int64]bool{},
					map[int64]string{
						1201: workbench_mod.WorkbenchDimensionCompany,
						2201: workbench_mod.WorkbenchDimensionUser,
					},
					nil
			})

		err := svc.ensureAtLeastOneWorkbenchVisible(context.Background(), 1, 2, &workbench_mod.RequestUpdateWorkbenchUserSetting{
			UserWorkbenchVisible:    ptrBool(false),
			DefaultWorkbenchVisible: ptrBool(false),
		}, &pkg.Device{Platform: "pc"})
		So(err, ShouldBeNil)
	})

	Convey("should allow when orders make one company workbench visible", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			setting: &rpc.WorkspaceSettingRepoImpl{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "GetUserWorkspaceSwitch",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return false, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "queryWorkbenchSortSetting",
			func(_ *Service, _ context.Context, _ int64) (*settingv3.WorkbenchSortSetting, error) {
				return &settingv3.WorkbenchSortSetting{}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getUserWorkbenchOrders",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device, _ *settingv3.WorkbenchSortSetting) ([]*workbench_mod.WorkbenchItem, map[int64]bool, map[int64]string, error) {
				return []*workbench_mod.WorkbenchItem{
						{ID: 1301, Name: "企业工作台A", IsHidden: workbench_mod.WorkbenchVisibleHidden},
						{ID: 1302, Name: "企业工作台B", IsHidden: workbench_mod.WorkbenchVisibleHidden},
					},
					map[int64]bool{},
					map[int64]string{
						1301: workbench_mod.WorkbenchDimensionCompany,
						1302: workbench_mod.WorkbenchDimensionCompany,
					},
					nil
			})

		err := svc.ensureAtLeastOneWorkbenchVisible(context.Background(), 1, 2, &workbench_mod.RequestUpdateWorkbenchUserSetting{
			UserWorkbenchVisible:    ptrBool(false),
			DefaultWorkbenchVisible: ptrBool(false),
			Orders: []workbench_mod.WorkbenchsOrder{
				{Id: 1301, IsHidden: false},
			},
		}, &pkg.Device{Platform: "pc"})
		So(err, ShouldBeNil)
	})

	Convey("should allow when user workspace on and personal workbench stays visible with no company workbench", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			setting: &rpc.WorkspaceSettingRepoImpl{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "GetUserWorkspaceSwitch",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "queryWorkbenchSortSetting",
			func(_ *Service, _ context.Context, _ int64) (*settingv3.WorkbenchSortSetting, error) {
				return &settingv3.WorkbenchSortSetting{}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getUserWorkbenchOrders",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device, _ *settingv3.WorkbenchSortSetting, _ bool) ([]*workbench_mod.WorkbenchItem, map[int64]bool, map[int64]string, error) {
				return []*workbench_mod.WorkbenchItem{
						{ID: 2201, Name: "成员工作台", IsHidden: workbench_mod.WorkbenchVisibleHidden},
					},
					map[int64]bool{},
					map[int64]string{2201: workbench_mod.WorkbenchDimensionUser},
					nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "batchUserWorkbenchInitializedSet",
			func(_ *Service, _ context.Context, ids []int64) (map[int64]struct{}, error) {
				out := make(map[int64]struct{}, len(ids))
				for _, id := range ids {
					if id == 2201 {
						out[id] = struct{}{}
					}
				}
				return out, nil
			})

		err := svc.ensureAtLeastOneWorkbenchVisible(context.Background(), 1, 2, &workbench_mod.RequestUpdateWorkbenchUserSetting{
			UserWorkbenchVisible:    ptrBool(true),
			DefaultWorkbenchVisible: ptrBool(false),
		}, &pkg.Device{Platform: "pc"})
		So(err, ShouldBeNil)
	})

	Convey("should allow when user_workbench_visible omitted but existing personal workbench visible", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			setting: &rpc.WorkspaceSettingRepoImpl{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "GetUserWorkspaceSwitch",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "queryWorkbenchSortSetting",
			func(_ *Service, _ context.Context, _ int64) (*settingv3.WorkbenchSortSetting, error) {
				return &settingv3.WorkbenchSortSetting{}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getUserWorkbenchOrders",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device, _ *settingv3.WorkbenchSortSetting, _ bool) ([]*workbench_mod.WorkbenchItem, map[int64]bool, map[int64]string, error) {
				return []*workbench_mod.WorkbenchItem{
						{ID: 1101, Name: "企业工作台", IsHidden: workbench_mod.WorkbenchVisibleHidden},
						{ID: 2201, Name: "个人工作台", IsHidden: workbench_mod.WorkbenchVisibleShow},
					},
					map[int64]bool{},
					map[int64]string{
						1101: workbench_mod.WorkbenchDimensionCompany,
						2201: workbench_mod.WorkbenchDimensionUser,
					},
					nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "batchUserWorkbenchInitializedSet",
			func(_ *Service, _ context.Context, ids []int64) (map[int64]struct{}, error) {
				out := make(map[int64]struct{}, len(ids))
				for _, id := range ids {
					if id == 2201 {
						out[id] = struct{}{}
					}
				}
				return out, nil
			})

		err := svc.ensureAtLeastOneWorkbenchVisible(context.Background(), 1, 2, &workbench_mod.RequestUpdateWorkbenchUserSetting{
			DefaultWorkbenchVisible: ptrBool(false),
		}, &pkg.Device{Platform: "pc"})
		So(err, ShouldBeNil)
	})

	Convey("should reject when only unfinished member workbench remains visible", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			setting: &rpc.WorkspaceSettingRepoImpl{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "GetUserWorkspaceSwitch",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "queryWorkbenchSortSetting",
			func(_ *Service, _ context.Context, _ int64) (*settingv3.WorkbenchSortSetting, error) {
				return &settingv3.WorkbenchSortSetting{}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getUserWorkbenchOrders",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device, _ *settingv3.WorkbenchSortSetting, _ bool) ([]*workbench_mod.WorkbenchItem, map[int64]bool, map[int64]string, error) {
				return []*workbench_mod.WorkbenchItem{
						{ID: 1101, Name: "企业工作台", IsHidden: workbench_mod.WorkbenchVisibleHidden},
						{ID: 9001, Name: "半成品成员台", IsHidden: workbench_mod.WorkbenchVisibleShow},
					},
					map[int64]bool{},
					map[int64]string{
						1101: workbench_mod.WorkbenchDimensionCompany,
						9001: workbench_mod.WorkbenchDimensionUser,
					},
					nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "batchUserWorkbenchInitializedSet",
			func(_ *Service, _ context.Context, ids []int64) (map[int64]struct{}, error) {
				return map[int64]struct{}{}, nil
			})

		err := svc.ensureAtLeastOneWorkbenchVisible(context.Background(), 1, 2, &workbench_mod.RequestUpdateWorkbenchUserSetting{
			DefaultWorkbenchVisible: ptrBool(false),
			Orders: []workbench_mod.WorkbenchsOrder{
				{Id: 1101, IsHidden: true},
			},
		}, &pkg.Device{Platform: "pc"})
		So(err, ShouldNotBeNil)
		So(err.Error(), ShouldContainSubstring, "至少保留一个可见工作台")
	})

	Convey("should reject when user_workbench_visible omitted and no visible workbench remains", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			setting: &rpc.WorkspaceSettingRepoImpl{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "GetUserWorkspaceSwitch",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "queryWorkbenchSortSetting",
			func(_ *Service, _ context.Context, _ int64) (*settingv3.WorkbenchSortSetting, error) {
				return &settingv3.WorkbenchSortSetting{}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getUserWorkbenchOrders",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device, _ *settingv3.WorkbenchSortSetting, _ bool) ([]*workbench_mod.WorkbenchItem, map[int64]bool, map[int64]string, error) {
				return []*workbench_mod.WorkbenchItem{
						{ID: 1101, Name: "企业工作台", IsHidden: workbench_mod.WorkbenchVisibleHidden},
						{ID: 2201, Name: "个人工作台", IsHidden: workbench_mod.WorkbenchVisibleHidden},
					},
					map[int64]bool{},
					map[int64]string{
						1101: workbench_mod.WorkbenchDimensionCompany,
						2201: workbench_mod.WorkbenchDimensionUser,
					},
					nil
			})

		err := svc.ensureAtLeastOneWorkbenchVisible(context.Background(), 1, 2, &workbench_mod.RequestUpdateWorkbenchUserSetting{
			DefaultWorkbenchVisible: ptrBool(false),
			Orders: []workbench_mod.WorkbenchsOrder{
				{Id: 1101, IsHidden: true},
			},
		}, &pkg.Device{Platform: "pc"})
		So(err, ShouldNotBeNil)
		So(err.Error(), ShouldContainSubstring, "至少保留一个可见工作台")
	})
}

func TestService_GetUserWorkbenchSetting_UserWorkbenchID(t *testing.T) {
	Convey("enterprise switch off clears personal workbench id; visible from orders ignored for id", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()
		oldConf := conf.Conf
		conf.Conf = &conf.Config{}
		defer func() { conf.Conf = oldConf }()

		svc := &Service{
			i18nService: &rpc.I18nRepoImpl{},
			setting:     &rpc.WorkspaceSettingRepoImpl{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "QueryWorkplatformSettingInfo",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (*workspace_mod.RespQueryWorkplatformSettingInfo, error) {
				return &workspace_mod.RespQueryWorkplatformSettingInfo{
					UserWorkspace:    false,
					DefaultWorkbench: true,
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "queryWorkbenchSortSetting",
			func(_ *Service, _ context.Context, _ int64) (*settingv3.WorkbenchSortSetting, error) {
				return &settingv3.WorkbenchSortSetting{}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getUserWorkbenchOrders",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device, _ *settingv3.WorkbenchSortSetting) ([]*workbench_mod.WorkbenchItem, map[int64]bool, map[int64]string, error) {
				return []*workbench_mod.WorkbenchItem{
						{ID: 1001, Name: "企业工作台", IsHidden: workbench_mod.WorkbenchVisibleShow},
						{ID: 2001, Name: "个人工作台", IsHidden: workbench_mod.WorkbenchVisibleShow},
					},
					map[int64]bool{2001: true},
					map[int64]string{
						1001: workbench_mod.WorkbenchDimensionCompany,
						2001: workbench_mod.WorkbenchDimensionUser,
					},
					nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.I18nRepoImpl{}), "GetContentByRecordIdsAndLangCode",
			func(_ *rpc.I18nRepoImpl, _ context.Context, _ *i18n_mod.GetContentByRecordIdsAndLangCode) (map[int64]map[i18n_mod.I18nKey]string, error) {
				return map[int64]map[i18n_mod.I18nKey]string{}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getDefaultWorkbenchIsHidden",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device) (bool, error) {
				return false, nil
			})

		resp, err := svc.GetUserWorkbenchSetting(context.Background(), 1, 2, &pkg.Device{Platform: "pc"})
		So(err, ShouldBeNil)
		So(resp, ShouldNotBeNil)
		So(resp.UserWorkbenchID, ShouldEqual, int64(0))
		So(resp.UserWorkbenchEnable, ShouldBeFalse)
		So(resp.UserWorkbenchVisible, ShouldBeFalse)
		So(resp.DefaultWorkbenchVisible, ShouldBeTrue)
		So(resp.DefaultWorkbench, ShouldBeTrue)
	})
	Convey("enterprise switch on returns personal id even when IsHidden; visible reflects visible表", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()
		oldConf := conf.Conf
		conf.Conf = &conf.Config{}
		defer func() { conf.Conf = oldConf }()

		svc := &Service{
			i18nService: &rpc.I18nRepoImpl{},
			setting:     &rpc.WorkspaceSettingRepoImpl{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "QueryWorkplatformSettingInfo",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (*workspace_mod.RespQueryWorkplatformSettingInfo, error) {
				return &workspace_mod.RespQueryWorkplatformSettingInfo{
					UserWorkspace:    true,
					DefaultWorkbench: true,
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "queryWorkbenchSortSetting",
			func(_ *Service, _ context.Context, _ int64) (*settingv3.WorkbenchSortSetting, error) {
				return &settingv3.WorkbenchSortSetting{}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getUserWorkbenchOrders",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device, _ *settingv3.WorkbenchSortSetting) ([]*workbench_mod.WorkbenchItem, map[int64]bool, map[int64]string, error) {
				return []*workbench_mod.WorkbenchItem{
						{ID: 1001, Name: "企业工作台", IsHidden: workbench_mod.WorkbenchVisibleShow},
						{ID: 2001, Name: "个人工作台", IsHidden: workbench_mod.WorkbenchVisibleHidden},
					},
					map[int64]bool{2001: true},
					map[int64]string{
						1001: workbench_mod.WorkbenchDimensionCompany,
						2001: workbench_mod.WorkbenchDimensionUser,
					},
					nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.I18nRepoImpl{}), "GetContentByRecordIdsAndLangCode",
			func(_ *rpc.I18nRepoImpl, _ context.Context, _ *i18n_mod.GetContentByRecordIdsAndLangCode) (map[int64]map[i18n_mod.I18nKey]string, error) {
				return map[int64]map[i18n_mod.I18nKey]string{}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getDefaultWorkbenchIsHidden",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device) (bool, error) {
				return false, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GetCustomWorkbenchsOrderWithCache",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ workbench_mod.WorkbenchOrderClientType) (*workbench_mod.WorkbenchUserOrderAndVisibleCache, error) {
				return &workbench_mod.WorkbenchUserOrderAndVisibleCache{VisibleMap: map[int64]workbench_mod.WorkbenchVisibleType{
					2001: workbench_mod.WorkbenchVisibleHidden,
				}}, nil
			})

		resp, err := svc.GetUserWorkbenchSetting(context.Background(), 1, 2, &pkg.Device{Platform: "pc"})
		So(err, ShouldBeNil)
		So(resp, ShouldNotBeNil)
		So(resp.UserWorkbenchID, ShouldEqual, int64(2001))
		So(resp.UserWorkbenchEnable, ShouldBeTrue)
		So(resp.UserWorkbenchVisible, ShouldBeFalse)
		So(resp.DefaultWorkbenchVisible, ShouldBeTrue)
	})
	Convey("enterprise switch on with disable sort and visibility still respects personal hidden state", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()
		oldConf := conf.Conf
		conf.Conf = &conf.Config{}
		defer func() { conf.Conf = oldConf }()

		svc := &Service{
			i18nService: &rpc.I18nRepoImpl{},
			setting:     &rpc.WorkspaceSettingRepoImpl{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "QueryWorkplatformSettingInfo",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (*workspace_mod.RespQueryWorkplatformSettingInfo, error) {
				return &workspace_mod.RespQueryWorkplatformSettingInfo{
					UserWorkspace:    true,
					DefaultWorkbench: true,
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "queryWorkbenchSortSetting",
			func(_ *Service, _ context.Context, _ int64) (*settingv3.WorkbenchSortSetting, error) {
				return &settingv3.WorkbenchSortSetting{
					DisableUserSort:       true,
					DisableUserVisibility: true,
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getUserWorkbenchOrders",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device, _ *settingv3.WorkbenchSortSetting) ([]*workbench_mod.WorkbenchItem, map[int64]bool, map[int64]string, error) {
				return []*workbench_mod.WorkbenchItem{
						{ID: 1001, Name: "企业工作台", IsHidden: workbench_mod.WorkbenchVisibleShow},
						{ID: 2001, Name: "个人工作台", IsHidden: workbench_mod.WorkbenchVisibleShow},
					},
					map[int64]bool{2001: true},
					map[int64]string{
						1001: workbench_mod.WorkbenchDimensionCompany,
						2001: workbench_mod.WorkbenchDimensionUser,
					},
					nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.I18nRepoImpl{}), "GetContentByRecordIdsAndLangCode",
			func(_ *rpc.I18nRepoImpl, _ context.Context, _ *i18n_mod.GetContentByRecordIdsAndLangCode) (map[int64]map[i18n_mod.I18nKey]string, error) {
				return map[int64]map[i18n_mod.I18nKey]string{}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getDefaultWorkbenchIsHidden",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device) (bool, error) {
				return false, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GetCustomWorkbenchsOrderWithCache",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ workbench_mod.WorkbenchOrderClientType) (*workbench_mod.WorkbenchUserOrderAndVisibleCache, error) {
				return &workbench_mod.WorkbenchUserOrderAndVisibleCache{VisibleMap: map[int64]workbench_mod.WorkbenchVisibleType{
					2001: workbench_mod.WorkbenchVisibleHidden,
				}}, nil
			})

		resp, err := svc.GetUserWorkbenchSetting(context.Background(), 1, 2, &pkg.Device{Platform: "pc"})
		So(err, ShouldBeNil)
		So(resp, ShouldNotBeNil)
		So(resp.UserWorkbenchID, ShouldEqual, int64(2001))
		So(resp.UserWorkbenchEnable, ShouldBeTrue)
		So(resp.UserWorkbenchVisible, ShouldBeFalse)
		So(resp.DefaultWorkbenchVisible, ShouldBeTrue)
	})

	Convey("enterprise switch on resolves personal id via getUserWorkbenchIDForSetting when orders omit user row", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()
		oldConf := conf.Conf
		conf.Conf = &conf.Config{}
		defer func() { conf.Conf = oldConf }()

		svc := &Service{
			i18nService:  &rpc.I18nRepoImpl{},
			setting:      &rpc.WorkspaceSettingRepoImpl{},
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "QueryWorkplatformSettingInfo",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (*workspace_mod.RespQueryWorkplatformSettingInfo, error) {
				return &workspace_mod.RespQueryWorkplatformSettingInfo{
					UserWorkspace:    true,
					DefaultWorkbench: true,
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "queryWorkbenchSortSetting",
			func(_ *Service, _ context.Context, _ int64) (*settingv3.WorkbenchSortSetting, error) {
				return &settingv3.WorkbenchSortSetting{}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getUserWorkbenchOrders",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device, _ *settingv3.WorkbenchSortSetting) ([]*workbench_mod.WorkbenchItem, map[int64]bool, map[int64]string, error) {
				return []*workbench_mod.WorkbenchItem{
						{ID: 23688, Name: "企业台", IsHidden: workbench_mod.WorkbenchVisibleShow},
					},
					map[int64]bool{23688: true},
					map[int64]string{
						23688: workbench_mod.WorkbenchDimensionCompany,
					},
					nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getUserWorkbenchIDForSetting",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device) (int64, error) {
				return 5078092, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, id int64) (*workbench_mod.DaoWorkbench, error) {
				if id == 5078092 {
					return &workbench_mod.DaoWorkbench{Name: "个人工作台"}, nil
				}
				return nil, model.ErrNoRows
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GetCustomWorkbenchsOrderWithCache",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ workbench_mod.WorkbenchOrderClientType) (*workbench_mod.WorkbenchUserOrderAndVisibleCache, error) {
				return &workbench_mod.WorkbenchUserOrderAndVisibleCache{VisibleMap: map[int64]workbench_mod.WorkbenchVisibleType{}}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.I18nRepoImpl{}), "GetContentByRecordIdsAndLangCode",
			func(_ *rpc.I18nRepoImpl, _ context.Context, _ *i18n_mod.GetContentByRecordIdsAndLangCode) (map[int64]map[i18n_mod.I18nKey]string, error) {
				return map[int64]map[i18n_mod.I18nKey]string{}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getDefaultWorkbenchIsHidden",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device) (bool, error) {
				return false, nil
			})

		resp, err := svc.GetUserWorkbenchSetting(context.Background(), 1, 2, &pkg.Device{Platform: "web"})
		So(err, ShouldBeNil)
		So(resp, ShouldNotBeNil)
		So(resp.UserWorkbenchID, ShouldEqual, int64(5078092))
		So(resp.UserWorkbenchEnable, ShouldBeTrue)
		So(resp.UserWorkbenchVisible, ShouldBeTrue)
		So(resp.UserWorkbenchName, ShouldEqual, "个人工作台")
		So(resp.DefaultWorkbenchVisible, ShouldBeTrue)
	})
}

func TestService_GetCustomWorkbenchSettingByUser_SwitchMatrixEffect(t *testing.T) {
	cases := []struct {
		name              string
		disableUserSort   bool
		disableUserVisble bool
	}{
		{name: "sort on visibility on", disableUserSort: false, disableUserVisble: false},
		{name: "sort on visibility off", disableUserSort: false, disableUserVisble: true},
		{name: "sort off visibility on", disableUserSort: true, disableUserVisble: false},
		{name: "sort off visibility off", disableUserSort: true, disableUserVisble: true},
	}

	for _, tt := range cases {
		tt := tt
		Convey("v1 setting "+tt.name, t, func() {
			customStub.CustomPatchReset()
			defer customStub.CustomPatchReset()

			oldConf := conf.Conf
			conf.Conf = &conf.Config{PrivateProductCode: "yundoc_lite"}
			defer func() { conf.Conf = oldConf }()

			svc := &Service{
				setting: &rpc.WorkspaceSettingRepoImpl{},
			}

			queryCalls := 0
			customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "queryWorkbenchSortSetting",
				func(_ *Service, _ context.Context, _ int64) (*settingv3.WorkbenchSortSetting, error) {
					queryCalls++
					return &settingv3.WorkbenchSortSetting{
						DisableUserSort:       tt.disableUserSort,
						DisableUserVisibility: tt.disableUserVisble,
					}, nil
				})
			customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "GetUserWorkspaceSwitch",
				func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
					return false, nil
				})
			customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getAvailableWorkbenchsByUser",
				func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device) ([]*workbench_mod.ResponseWorkbenchBrief, map[int64]bool, map[int64]string, error) {
					return []*workbench_mod.ResponseWorkbenchBrief{
							{Id: 1001, Name: "企业工作台", Utime: 1},
						},
						map[int64]bool{},
						map[int64]string{1001: workbench_mod.WorkbenchDimensionCompany},
						nil
				})
			customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "IsCustomWorkspaceOn",
				func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
					return false, nil
				})
			customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "IsDefaultWorkbenchOn",
				func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
					return true, nil
				})
			customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getDefaultWorkbenchIsHidden",
				func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device) (bool, error) {
					return false, nil
				})
			customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GetWorkbenchListStyleByCompId",
				func(_ *Service, _ context.Context, _ int64, _ *pkg.Device) (workbench_mod.WorkbenchListStyle, error) {
					return workbench_mod.WorkbenchListStyleTabs, nil
				})

			resp, err := svc.GetCustomWorkbenchSettingByUser(context.Background(), 1, 2, &pkg.Device{Platform: "pc"})
			So(err, ShouldBeNil)
			So(resp, ShouldNotBeNil)
			So(queryCalls, ShouldEqual, 0)
			So(resp.CustomWorkbench, ShouldNotBeNil)
			So(len(resp.CustomWorkbench.Workbenchs), ShouldEqual, 1)
		})
	}
}

func TestService_GetCustomWorkbenchSettingByUserV2_SwitchMatrixEffect(t *testing.T) {
	cases := []struct {
		name                string
		disableUserSort     bool
		disableUserVisible  bool
		expectedDisableSort bool
		expectedDisableVis  bool
	}{
		{name: "sort on visibility on", disableUserSort: false, disableUserVisible: false, expectedDisableSort: false, expectedDisableVis: false},
		{name: "sort on visibility off", disableUserSort: false, disableUserVisible: true, expectedDisableSort: false, expectedDisableVis: true},
		{name: "sort off visibility on", disableUserSort: true, disableUserVisible: false, expectedDisableSort: true, expectedDisableVis: false},
		{name: "sort off visibility off", disableUserSort: true, disableUserVisible: true, expectedDisableSort: true, expectedDisableVis: true},
	}

	for _, tt := range cases {
		tt := tt
		Convey("v2 setting "+tt.name, t, func() {
			customStub.CustomPatchReset()
			defer customStub.CustomPatchReset()

			svc := &Service{
				workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
				setting:      &rpc.WorkspaceSettingRepoImpl{},
			}

			customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "GetUserWorkspaceSwitch",
				func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
					return false, nil
				})
			customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "queryWorkbenchSortSetting",
				func(_ *Service, _ context.Context, _ int64) (*settingv3.WorkbenchSortSetting, error) {
					return &settingv3.WorkbenchSortSetting{
						DisableUserSort:       tt.disableUserSort,
						DisableUserVisibility: tt.disableUserVisible,
					}, nil
				})

			gotDisableSort := false
			gotDisableVisible := false
			customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getUserWorkbenchOrders",
				func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device, setting *settingv3.WorkbenchSortSetting) ([]*workbench_mod.WorkbenchItem, map[int64]bool, map[int64]string, error) {
					gotDisableSort = setting.DisableUserSort
					gotDisableVisible = setting.DisableUserVisibility
					return []*workbench_mod.WorkbenchItem{
							{ID: 1001, Name: "企业工作台", IsHidden: workbench_mod.WorkbenchVisibleShow},
						},
						map[int64]bool{},
						map[int64]string{1001: workbench_mod.WorkbenchDimensionCompany},
						nil
				})
			customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getVisitedWorkbenchSet",
				func(_ *Service, _ context.Context, _ int64, _ []int64) (map[int64]bool, error) {
					return map[int64]bool{}, nil
				})
			customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchByIDs",
				func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ []int64) ([]*workbench_mod.DaoWorkbench, error) {
					return []*workbench_mod.DaoWorkbench{
						{WorkbenchId: 1001, Ctime: conf.DefaultCustomWorkbenchCutoffTimeline + 1, Utime: 1},
					}, nil
				})
			customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "overwriteWorkbenchsI18nName",
				func(_ *Service, _ context.Context, _ []*workbench_mod.ResponseWorkbenchBrief) error {
					return nil
				})
			customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "IsCustomWorkspaceOn",
				func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
					return false, nil
				})
			customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "IsDefaultWorkbenchOn",
				func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
					return true, nil
				})
			customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getDefaultWorkbenchIsHidden",
				func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device) (bool, error) {
					return false, nil
				})
			customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GetWorkbenchListStyleByCompId",
				func(_ *Service, _ context.Context, _ int64, _ *pkg.Device) (workbench_mod.WorkbenchListStyle, error) {
					return workbench_mod.WorkbenchListStyleTabs, nil
				})

			resp, err := svc.GetCustomWorkbenchSettingByUserV2(context.Background(), 1, 2, &pkg.Device{Platform: "pc"})
			So(err, ShouldBeNil)
			So(resp, ShouldNotBeNil)
			So(gotDisableSort, ShouldEqual, tt.expectedDisableSort)
			So(gotDisableVisible, ShouldEqual, tt.expectedDisableVis)
			So(resp.CustomWorkbench, ShouldNotBeNil)
			So(len(resp.CustomWorkbench.Workbenchs), ShouldEqual, 1)
		})
	}
}

func TestService_GetUserWorkbenchSetting_SwitchMatrixEffect(t *testing.T) {
	cases := []struct {
		name                   string
		disableUserSort        bool
		disableUserVisibility  bool
		expectedReadDisableSor bool
		expectedReadDisableVis bool
	}{
		{name: "sort on visibility on", disableUserSort: false, disableUserVisibility: false, expectedReadDisableSor: false, expectedReadDisableVis: false},
		{name: "sort on visibility off", disableUserSort: false, disableUserVisibility: true, expectedReadDisableSor: false, expectedReadDisableVis: false},
		{name: "sort off visibility on", disableUserSort: true, disableUserVisibility: false, expectedReadDisableSor: false, expectedReadDisableVis: false},
		{name: "sort off visibility off", disableUserSort: true, disableUserVisibility: true, expectedReadDisableSor: false, expectedReadDisableVis: false},
	}

	for _, tt := range cases {
		tt := tt
		Convey("/user/setting "+tt.name, t, func() {
			customStub.CustomPatchReset()
			defer customStub.CustomPatchReset()

			svc := &Service{
				i18nService: &rpc.I18nRepoImpl{},
				setting:     &rpc.WorkspaceSettingRepoImpl{},
			}

			customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "QueryWorkplatformSettingInfo",
				func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (*workspace_mod.RespQueryWorkplatformSettingInfo, error) {
					return &workspace_mod.RespQueryWorkplatformSettingInfo{
						UserWorkspace:    false,
						DefaultWorkbench: true,
					}, nil
				})
			customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "queryWorkbenchSortSetting",
				func(_ *Service, _ context.Context, _ int64) (*settingv3.WorkbenchSortSetting, error) {
					return &settingv3.WorkbenchSortSetting{
						DisableUserSort:       tt.disableUserSort,
						DisableUserVisibility: tt.disableUserVisibility,
					}, nil
				})
			gotReadDisableSort := true
			gotReadDisableVisible := true
			customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getUserWorkbenchOrders",
				func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device, setting *settingv3.WorkbenchSortSetting) ([]*workbench_mod.WorkbenchItem, map[int64]bool, map[int64]string, error) {
					gotReadDisableSort = setting.DisableUserSort
					gotReadDisableVisible = setting.DisableUserVisibility
					return []*workbench_mod.WorkbenchItem{
							{ID: 1001, Name: "企业工作台", IsHidden: workbench_mod.WorkbenchVisibleShow},
						},
						map[int64]bool{},
						map[int64]string{
							1001: workbench_mod.WorkbenchDimensionCompany,
						},
						nil
				})
			customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.I18nRepoImpl{}), "GetContentByRecordIdsAndLangCode",
				func(_ *rpc.I18nRepoImpl, _ context.Context, _ *i18n_mod.GetContentByRecordIdsAndLangCode) (map[int64]map[i18n_mod.I18nKey]string, error) {
					return map[int64]map[i18n_mod.I18nKey]string{}, nil
				})
			customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getDefaultWorkbenchIsHidden",
				func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device) (bool, error) {
					return false, nil
				})

			resp, err := svc.GetUserWorkbenchSetting(kcontexts.WithLang(context.Background(), string(i18n_mod.I18nLangCodeZhCn)), 1, 2, &pkg.Device{Platform: "pc"})
			So(err, ShouldBeNil)
			So(resp, ShouldNotBeNil)
			So(gotReadDisableSort, ShouldEqual, tt.expectedReadDisableSor)
			So(gotReadDisableVisible, ShouldEqual, tt.expectedReadDisableVis)
			So(resp.DisableUserSort, ShouldEqual, tt.disableUserSort)
			So(resp.DisableUserVisibility, ShouldEqual, tt.disableUserVisibility)
			So(len(resp.Workbenchs), ShouldEqual, 1)
		})
	}
}

func TestService_SetWorkbenchsOrderV2_SortVisibilitySwitch(t *testing.T) {
	Convey("allow sort and allow visibility should update sort and visibility", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{}
		visibleOnlyCalled := false
		sortAndVisibleCalled := false
		sortAndVisibleNeedUpdateVisible := false
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "WithUserWorkbenchOrderLock",
			func(_ *Service, _ context.Context, _, _ int64, fn func() error) error {
				return fn()
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "queryWorkbenchSortSetting",
			func(_ *Service, _ context.Context, _ int64) (*settingv3.WorkbenchSortSetting, error) {
				return &settingv3.WorkbenchSortSetting{
					DisableUserSort:       false,
					DisableUserVisibility: false,
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "handleVisibleUpdateOnly",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *workbench_mod.RequestUpdateWorkbenchsOrderV2, _ bool, _ *pkg.Device) error {
				visibleOnlyCalled = true
				return nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "handleSortAndVisibleUpdate",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *workbench_mod.RequestUpdateWorkbenchsOrderV2, _ workbench_mod.WorkbenchOrderClientType, needUpdateVisible bool, _ *pkg.Device) error {
				sortAndVisibleCalled = true
				sortAndVisibleNeedUpdateVisible = needUpdateVisible
				return nil
			})

		err := svc.SetWorkbenchsOrderV2(context.Background(), 1, 2, &workbench_mod.RequestUpdateWorkbenchsOrderV2{
			Orders: []workbench_mod.WorkbenchsOrder{{Id: 1001, IsHidden: true}},
		}, &pkg.Device{Platform: "pc"})
		So(err, ShouldBeNil)
		So(visibleOnlyCalled, ShouldBeFalse)
		So(sortAndVisibleCalled, ShouldBeTrue)
		So(sortAndVisibleNeedUpdateVisible, ShouldBeTrue)
	})

	Convey("allow sort but disable visibility should update sort only", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{}
		visibleOnlyCalled := false
		sortAndVisibleCalled := false
		sortAndVisibleNeedUpdateVisible := true
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "WithUserWorkbenchOrderLock",
			func(_ *Service, _ context.Context, _, _ int64, fn func() error) error {
				return fn()
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "queryWorkbenchSortSetting",
			func(_ *Service, _ context.Context, _ int64) (*settingv3.WorkbenchSortSetting, error) {
				return &settingv3.WorkbenchSortSetting{
					DisableUserSort:       false,
					DisableUserVisibility: true,
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "handleVisibleUpdateOnly",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *workbench_mod.RequestUpdateWorkbenchsOrderV2, _ bool, _ *pkg.Device) error {
				visibleOnlyCalled = true
				return nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "handleSortAndVisibleUpdate",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *workbench_mod.RequestUpdateWorkbenchsOrderV2, _ workbench_mod.WorkbenchOrderClientType, needUpdateVisible bool, _ *pkg.Device) error {
				sortAndVisibleCalled = true
				sortAndVisibleNeedUpdateVisible = needUpdateVisible
				return nil
			})

		err := svc.SetWorkbenchsOrderV2(context.Background(), 1, 2, &workbench_mod.RequestUpdateWorkbenchsOrderV2{
			Orders: []workbench_mod.WorkbenchsOrder{{Id: 1001, IsHidden: true}},
		}, &pkg.Device{Platform: "pc"})
		So(err, ShouldBeNil)
		So(visibleOnlyCalled, ShouldBeFalse)
		So(sortAndVisibleCalled, ShouldBeTrue)
		So(sortAndVisibleNeedUpdateVisible, ShouldBeFalse)
	})

	Convey("disable sort but allow visibility should update visibility only", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{}
		visibleOnlyCalled := false
		sortAndVisibleCalled := false
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "WithUserWorkbenchOrderLock",
			func(_ *Service, _ context.Context, _, _ int64, fn func() error) error {
				return fn()
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "queryWorkbenchSortSetting",
			func(_ *Service, _ context.Context, _ int64) (*settingv3.WorkbenchSortSetting, error) {
				return &settingv3.WorkbenchSortSetting{
					DisableUserSort:       true,
					DisableUserVisibility: false,
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "handleVisibleUpdateOnly",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *workbench_mod.RequestUpdateWorkbenchsOrderV2, needUpdateVisible bool, _ *pkg.Device) error {
				visibleOnlyCalled = true
				So(needUpdateVisible, ShouldBeTrue)
				return nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "handleSortAndVisibleUpdate",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *workbench_mod.RequestUpdateWorkbenchsOrderV2, _ workbench_mod.WorkbenchOrderClientType, _ bool, _ *pkg.Device) error {
				sortAndVisibleCalled = true
				return nil
			})

		err := svc.SetWorkbenchsOrderV2(context.Background(), 1, 2, &workbench_mod.RequestUpdateWorkbenchsOrderV2{
			Orders: []workbench_mod.WorkbenchsOrder{{Id: 1001, IsHidden: true}},
		}, &pkg.Device{Platform: "pc"})
		So(err, ShouldBeNil)
		So(visibleOnlyCalled, ShouldBeTrue)
		So(sortAndVisibleCalled, ShouldBeFalse)
	})

	Convey("disable sort and disable visibility should skip all updates", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{}
		visibleOnlyCalled := false
		sortAndVisibleCalled := false
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "WithUserWorkbenchOrderLock",
			func(_ *Service, _ context.Context, _, _ int64, fn func() error) error {
				return fn()
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "queryWorkbenchSortSetting",
			func(_ *Service, _ context.Context, _ int64) (*settingv3.WorkbenchSortSetting, error) {
				return &settingv3.WorkbenchSortSetting{
					DisableUserSort:       true,
					DisableUserVisibility: true,
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "handleVisibleUpdateOnly",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *workbench_mod.RequestUpdateWorkbenchsOrderV2, _ bool, _ *pkg.Device) error {
				visibleOnlyCalled = true
				return nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "handleSortAndVisibleUpdate",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *workbench_mod.RequestUpdateWorkbenchsOrderV2, _ workbench_mod.WorkbenchOrderClientType, _ bool, _ *pkg.Device) error {
				sortAndVisibleCalled = true
				return nil
			})

		err := svc.SetWorkbenchsOrderV2(context.Background(), 1, 2, &workbench_mod.RequestUpdateWorkbenchsOrderV2{
			Orders: []workbench_mod.WorkbenchsOrder{{Id: 1001, IsHidden: true}},
		}, &pkg.Device{Platform: "pc"})
		So(err, ShouldBeNil)
		So(visibleOnlyCalled, ShouldBeFalse)
		So(sortAndVisibleCalled, ShouldBeFalse)
	})
}

func TestService_UpdateCustomWorkbenchSortSetting_SaveSwitches(t *testing.T) {
	Convey("enable user sort and visibility", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			setting: &rpc.WorkspaceSettingRepoImpl{},
		}
		called := false
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "SetWorkbenchSortSetting",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, compId int64, userId int64, setting *settingv3.WorkbenchSortSetting) error {
				called = true
				So(compId, ShouldEqual, int64(1))
				So(userId, ShouldEqual, int64(2))
				So(setting, ShouldNotBeNil)
				So(setting.DisableUserSort, ShouldBeFalse)
				So(setting.DisableUserVisibility, ShouldBeFalse)
				return nil
			})

		err := svc.UpdateCustomWorkbenchSortSetting(context.Background(), 1, 2, &workbench_mod.WorkbenchSortSettingsReq{
			EnableUserSort:       ptrBool(true),
			EnableUserVisibility: ptrBool(true),
		})
		So(err, ShouldBeNil)
		So(called, ShouldBeTrue)
	})

	Convey("enable user sort and disable visibility", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			setting: &rpc.WorkspaceSettingRepoImpl{},
		}
		called := false
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "SetWorkbenchSortSetting",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, compId int64, userId int64, setting *settingv3.WorkbenchSortSetting) error {
				called = true
				So(compId, ShouldEqual, int64(1))
				So(userId, ShouldEqual, int64(2))
				So(setting, ShouldNotBeNil)
				So(setting.DisableUserSort, ShouldBeFalse)
				So(setting.DisableUserVisibility, ShouldBeTrue)
				return nil
			})

		err := svc.UpdateCustomWorkbenchSortSetting(context.Background(), 1, 2, &workbench_mod.WorkbenchSortSettingsReq{
			EnableUserSort:       ptrBool(true),
			EnableUserVisibility: ptrBool(false),
		})
		So(err, ShouldBeNil)
		So(called, ShouldBeTrue)
	})

	Convey("disable user sort and enable visibility", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			setting: &rpc.WorkspaceSettingRepoImpl{},
		}
		called := false
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "SetWorkbenchSortSetting",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, compId int64, userId int64, setting *settingv3.WorkbenchSortSetting) error {
				called = true
				So(compId, ShouldEqual, int64(1))
				So(userId, ShouldEqual, int64(2))
				So(setting, ShouldNotBeNil)
				So(setting.DisableUserSort, ShouldBeTrue)
				So(setting.DisableUserVisibility, ShouldBeFalse)
				return nil
			})

		err := svc.UpdateCustomWorkbenchSortSetting(context.Background(), 1, 2, &workbench_mod.WorkbenchSortSettingsReq{
			EnableUserSort:       ptrBool(false),
			EnableUserVisibility: ptrBool(true),
		})
		So(err, ShouldBeNil)
		So(called, ShouldBeTrue)
	})

	Convey("disable user sort and visibility", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			setting: &rpc.WorkspaceSettingRepoImpl{},
		}
		called := false
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "SetWorkbenchSortSetting",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, compId int64, userId int64, setting *settingv3.WorkbenchSortSetting) error {
				called = true
				So(compId, ShouldEqual, int64(1))
				So(userId, ShouldEqual, int64(2))
				So(setting, ShouldNotBeNil)
				So(setting.DisableUserSort, ShouldBeTrue)
				So(setting.DisableUserVisibility, ShouldBeTrue)
				return nil
			})

		err := svc.UpdateCustomWorkbenchSortSetting(context.Background(), 1, 2, &workbench_mod.WorkbenchSortSettingsReq{
			EnableUserSort:       ptrBool(false),
			EnableUserVisibility: ptrBool(false),
		})
		So(err, ShouldBeNil)
		So(called, ShouldBeTrue)
	})
}

func TestService_SetWorkbenchUserSetting_UpdateUserAndDefaultVisibility(t *testing.T) {
	Convey("admin allows user sort and visibility", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			cache: &customWorkbenchCache{},
		}

		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "ensureAtLeastOneWorkbenchVisible",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *workbench_mod.RequestUpdateWorkbenchUserSetting, _ *pkg.Device) error {
				return nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getOrCreateUserWorkbenchID",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device) (int64, error) {
				return 9001, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "WithUserWorkbenchOrderLock",
			func(_ *Service, _ context.Context, _, _ int64, fn func() error) error {
				return fn()
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "setWorkbenchsOrderV2Locked",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *workbench_mod.RequestUpdateWorkbenchsOrderV2, _ *pkg.Device) error {
				return nil
			})

		visibleCalls := map[int64]bool{}
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "setWorkbenchVisibility",
			func(_ *Service, _ context.Context, _ int64, _ int64, workbenchID int64, visible bool) error {
				visibleCalls[workbenchID] = visible
				return nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "updateUserWorkbenchNameByPreference",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ string) error {
				return nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&customWorkbenchCache{}), "DelWorkbenchOrderCacheFixedTypes",
			func(_ *customWorkbenchCache, _ context.Context, _ int64, _ int64) error {
				return nil
			})

		err := svc.SetWorkbenchUserSetting(context.Background(), 1, 2, &workbench_mod.RequestUpdateWorkbenchUserSetting{
			UserWorkbenchVisible:    ptrBool(false),
			DefaultWorkbenchVisible: ptrBool(true),
			Orders: []workbench_mod.WorkbenchsOrder{
				{Id: 1001, IsHidden: false},
			},
		}, &pkg.Device{Platform: "pc"})
		So(err, ShouldBeNil)
		So(visibleCalls[9001], ShouldBeFalse)
		So(visibleCalls[workbench_mod.DefaultWorkbenchVirtualID], ShouldBeTrue)
	})

	Convey("admin disables user sort and visibility", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			cache: &customWorkbenchCache{},
		}

		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "ensureAtLeastOneWorkbenchVisible",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *workbench_mod.RequestUpdateWorkbenchUserSetting, _ *pkg.Device) error {
				return nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getOrCreateUserWorkbenchID",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device) (int64, error) {
				return 9002, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "WithUserWorkbenchOrderLock",
			func(_ *Service, _ context.Context, _, _ int64, fn func() error) error {
				return fn()
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "setWorkbenchsOrderV2Locked",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *workbench_mod.RequestUpdateWorkbenchsOrderV2, _ *pkg.Device) error {
				return nil
			})

		visibleCalls := map[int64]bool{}
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "setWorkbenchVisibility",
			func(_ *Service, _ context.Context, _ int64, _ int64, workbenchID int64, visible bool) error {
				visibleCalls[workbenchID] = visible
				return nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "updateUserWorkbenchNameByPreference",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ string) error {
				return nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&customWorkbenchCache{}), "DelWorkbenchOrderCacheFixedTypes",
			func(_ *customWorkbenchCache, _ context.Context, _ int64, _ int64) error {
				return nil
			})

		err := svc.SetWorkbenchUserSetting(context.Background(), 1, 2, &workbench_mod.RequestUpdateWorkbenchUserSetting{
			UserWorkbenchVisible:    ptrBool(true),
			DefaultWorkbenchVisible: ptrBool(false),
			Orders: []workbench_mod.WorkbenchsOrder{
				{Id: 1001, IsHidden: true},
			},
		}, &pkg.Device{Platform: "pc"})
		So(err, ShouldBeNil)
		So(visibleCalls[9002], ShouldBeTrue)
		So(visibleCalls[workbench_mod.DefaultWorkbenchVirtualID], ShouldBeFalse)
	})

	Convey("omit user_workbench fields should skip personal workbench write", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			cache: &customWorkbenchCache{},
		}

		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "ensureAtLeastOneWorkbenchVisible",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *workbench_mod.RequestUpdateWorkbenchUserSetting, _ *pkg.Device) error {
				return nil
			})

		getUserWorkbenchIDCalled := false
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getOrCreateUserWorkbenchID",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device) (int64, error) {
				getUserWorkbenchIDCalled = true
				return 9003, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "WithUserWorkbenchOrderLock",
			func(_ *Service, _ context.Context, _, _ int64, fn func() error) error {
				return fn()
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "setWorkbenchsOrderV2Locked",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *workbench_mod.RequestUpdateWorkbenchsOrderV2, _ *pkg.Device) error {
				return nil
			})

		visibleCalls := map[int64]bool{}
		updateNameCalled := false
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "setWorkbenchVisibility",
			func(_ *Service, _ context.Context, _ int64, _ int64, workbenchID int64, visible bool) error {
				visibleCalls[workbenchID] = visible
				return nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "updateUserWorkbenchNameByPreference",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ string) error {
				updateNameCalled = true
				return nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&customWorkbenchCache{}), "DelWorkbenchOrderCacheFixedTypes",
			func(_ *customWorkbenchCache, _ context.Context, _ int64, _ int64) error {
				return nil
			})

		err := svc.SetWorkbenchUserSetting(context.Background(), 1, 2, &workbench_mod.RequestUpdateWorkbenchUserSetting{
			DefaultWorkbenchVisible: ptrBool(true),
			Orders: []workbench_mod.WorkbenchsOrder{
				{Id: 1001, IsHidden: false},
			},
		}, &pkg.Device{Platform: "pc"})
		So(err, ShouldBeNil)
		So(getUserWorkbenchIDCalled, ShouldBeFalse)
		So(updateNameCalled, ShouldBeFalse)
		_, personalTouched := visibleCalls[9003]
		So(personalTouched, ShouldBeFalse)
		So(visibleCalls[workbench_mod.DefaultWorkbenchVirtualID], ShouldBeTrue)
	})
}

func TestService_buildDefaultUserWorkbenchI18nData(t *testing.T) {
	Convey("default personal workbench i18n names", t, func() {
		svc := &Service{}
		data := svc.buildDefaultUserWorkbenchI18nData()
		So(len(data), ShouldEqual, len(i18n_mod.GetSupportMLang()))
		for _, item := range data {
			So(item, ShouldNotBeNil)
			So(item.Columns, ShouldNotBeNil)
			got := item.Columns[i18n_mod.KeyWorkbenchName]
			expect := svc.getDefaultUserWorkbenchName(item.LangCode)
			So(got, ShouldEqual, expect)
		}
	})
}

func TestService_getDefaultUserWorkbenchName(t *testing.T) {
	Convey("fallback to zh-CN text from lang words", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{}
		customStub.patches.ApplyFunc(i18n_mod.GetI18nMsg, func(key, lang string) string {
			if key != userWorkbenchDefaultNameI18n {
				return ""
			}
			if lang == string(i18n_mod.I18nLangCodeZhCn) {
				return "语料中文默认名"
			}
			return ""
		})

		got := svc.getDefaultUserWorkbenchName(i18n_mod.I18nLangCodeEnUs)
		So(got, ShouldEqual, "语料中文默认名")
	})

	Convey("fallback to hardcoded default when lang words missing", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{}
		customStub.patches.ApplyFunc(i18n_mod.GetI18nMsg, func(key, lang string) string {
			return ""
		})

		got := svc.getDefaultUserWorkbenchName(i18n_mod.I18nLangCodeEnUs)
		So(got, ShouldEqual, userWorkbenchDefaultName)
	})
}

func TestService_buildUserWorkbenchNameI18nData(t *testing.T) {
	Convey("custom personal workbench name uses same text in all languages", t, func() {
		svc := &Service{}
		name := "我的工作台A"
		data := svc.buildUserWorkbenchNameI18nData(name)
		So(len(data), ShouldEqual, len(i18n_mod.GetSupportMLang()))
		for _, item := range data {
			So(item, ShouldNotBeNil)
			So(item.Columns, ShouldNotBeNil)
			So(item.Columns[i18n_mod.KeyWorkbenchName], ShouldEqual, name)
		}
	})
}

func TestService_updateUserWorkbenchNameByPreference_RemoveSpaces(t *testing.T) {
	Convey("should remove spaces before updating user workbench name", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
		}

		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchByID",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64) (*workbench_mod.DaoWorkbench, error) {
				return &workbench_mod.DaoWorkbench{
					Name:               "旧名称",
					WorkbenchDimension: workbench_mod.WorkbenchDimensionUser,
				}, nil
			})

		updatedName := ""
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "UpdateCustomWorkbench",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, update *workbench_mod.DaoUpdateWorkbench) error {
				So(update, ShouldNotBeNil)
				So(update.Name, ShouldNotBeNil)
				updatedName = *update.Name
				return nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "saveWorkbenchNameI18nData",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ []*i18n_mod.I18nRespData) error {
				return nil
			})

		err := svc.updateUserWorkbenchNameByPreference(context.Background(), 1, 2, " 我 的 \t工 作 台\u3000A ")
		So(err, ShouldBeNil)
		So(updatedName, ShouldEqual, "我的工作台A")
	})
}

func TestRequestUpdateWorkbenchUserSetting_Verify_UTF16Length(t *testing.T) {
	Convey("should validate user workbench name by utf16 code unit length", t, func() {
		baseReq := &workbench_mod.RequestUpdateWorkbenchUserSetting{
			UserWorkbenchVisible:    ptrBool(true),
			DefaultWorkbenchVisible: ptrBool(true),
		}

		name20 := ""
		for i := 0; i < 20; i++ {
			name20 += "😀"
		}
		req20 := *baseReq
		req20.UserWorkbenchName = name20
		err := req20.Verify()
		So(err, ShouldBeNil)

		name21 := name20 + "😀"
		req21 := *baseReq
		req21.UserWorkbenchName = name21
		err = req21.Verify()
		So(err, ShouldNotBeNil)
		So(err.Error(), ShouldContainSubstring, "工作台名称最多不超过40个字符")

		reqMixed := *baseReq
		reqMixed.UserWorkbenchName = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa😀"
		err = reqMixed.Verify()
		So(err, ShouldNotBeNil)
		So(err.Error(), ShouldContainSubstring, "工作台名称最多不超过40个字符")

		reqBoundary := *baseReq
		reqBoundary.UserWorkbenchName = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa😀"
		err = reqBoundary.Verify()
		So(err, ShouldBeNil)
	})

	Convey("user_workbench_visible is optional; default_workbench_visible remains required", t, func() {
		err := (&workbench_mod.RequestUpdateWorkbenchUserSetting{
			DefaultWorkbenchVisible: ptrBool(true),
		}).Verify()
		So(err, ShouldBeNil)

		err = (&workbench_mod.RequestUpdateWorkbenchUserSetting{
			UserWorkbenchVisible: ptrBool(true),
		}).Verify()
		So(err, ShouldNotBeNil)
		So(err.Error(), ShouldContainSubstring, "empty default_workbench_visible")
	})
}

func TestUpdateCustomWorkbenchPO_VerifyForUpdate_UTF16Length(t *testing.T) {
	Convey("should validate user workbench name by utf16 in update po verify", t, func() {
		po := &workbench_mod.UpdateCustomWorkbenchPO{
			Name: "😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀",
			Members: []*workbench_mod.RequestWorkbenchMember{
				{Id: 1, Type: workbench_mod.WorkbenchMemberTypeComp},
			},
		}
		err := po.VerifyForUpdate(kcontexts.WithLang(context.Background(), string(i18n_mod.I18nLangCodeZhCn)), workbench_mod.WorkbenchDimensionUser)
		So(err, ShouldBeNil)

		po.Name += "😀"
		err = po.VerifyForUpdate(kcontexts.WithLang(context.Background(), string(i18n_mod.I18nLangCodeZhCn)), workbench_mod.WorkbenchDimensionUser)
		So(err, ShouldNotBeNil)
		So(err.Error(), ShouldContainSubstring, "工作台名称最多不超过40个字符")

		po.Name = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa😀"
		err = po.VerifyForUpdate(kcontexts.WithLang(context.Background(), string(i18n_mod.I18nLangCodeZhCn)), workbench_mod.WorkbenchDimensionUser)
		So(err, ShouldBeNil)
	})
}

func TestUpdateCustomWorkbenchPO_VerifyForUpdate_CompanyNameLengthRegression(t *testing.T) {
	Convey("should keep company workbench name rule as 50 runes", t, func() {
		name50 := ""
		for i := 0; i < 50; i++ {
			name50 += "😀"
		}
		po := &workbench_mod.UpdateCustomWorkbenchPO{
			Name: name50,
			Members: []*workbench_mod.RequestWorkbenchMember{
				{Id: 1, Type: workbench_mod.WorkbenchMemberTypeComp},
			},
		}
		err := po.VerifyForUpdate(kcontexts.WithLang(context.Background(), string(i18n_mod.I18nLangCodeZhCn)), workbench_mod.WorkbenchDimensionCompany)
		So(err, ShouldBeNil)

		po.Name += "😀"
		err = po.VerifyForUpdate(kcontexts.WithLang(context.Background(), string(i18n_mod.I18nLangCodeZhCn)), workbench_mod.WorkbenchDimensionCompany)
		So(err, ShouldNotBeNil)
		So(err.Error(), ShouldContainSubstring, "工作台名称最多不超过50个字符")
	})
}

func TestCheckI18nDataForWorkbenchDimension_UserWorkbenchUTF16Rule(t *testing.T) {
	Convey("should apply utf16 limit only for user workbench i18n name", t, func() {
		data := []*i18n_mod.I18nRespData{
			{
				LangCode: i18n_mod.I18nLangCodeZhCn,
				Columns: map[i18n_mod.I18nKey]string{
					i18n_mod.KeyWorkbenchName: "😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀",
				},
			},
		}
		err := i18n_mod.CheckI18nDataForWorkbenchDimension(data, i18n_mod.SceneWorkbenchInfo, i18n_mod.AllLangCode, []i18n_mod.I18nKey{i18n_mod.KeyWorkbenchName}, true)
		So(err, ShouldBeNil)

		data[0].Columns[i18n_mod.KeyWorkbenchName] += "😀"
		err = i18n_mod.CheckI18nDataForWorkbenchDimension(data, i18n_mod.SceneWorkbenchInfo, i18n_mod.AllLangCode, []i18n_mod.I18nKey{i18n_mod.KeyWorkbenchName}, true)
		So(err, ShouldNotBeNil)

		err = i18n_mod.CheckI18nDataForWorkbenchDimension(data, i18n_mod.SceneWorkbenchInfo, i18n_mod.AllLangCode, []i18n_mod.I18nKey{i18n_mod.KeyWorkbenchName}, false)
		So(err, ShouldNotBeNil)
	})
}

func ptrBool(v bool) *bool {
	return &v
}

func TestService_UpdateCustomWorkbenchAdmins_CompanyScope(t *testing.T) {
	Convey("UpdateCustomWorkbenchAdmins same-company scope", t, func() {
		const (
			compID      int64 = 100
			userID      int64 = 1
			workbenchID int64 = 9001
			adminUID    int64 = 2001
			partnerUID  int64 = 3001
			foreignUID  int64 = 4001
		)

		patchCommon := func(svc *Service, wbCompID int64) {
			customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchByID",
				func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, id int64) (*workbench_mod.DaoWorkbench, error) {
					So(id, ShouldEqual, workbenchID)
					return &workbench_mod.DaoWorkbench{
						Id:          workbenchID,
						WorkbenchId: workbenchID,
						CompId:      wbCompID,
						Name:        "wb",
						Status:      workbench_mod.WorkbenchStatusActive,
					}, nil
				})
			customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchMembersByRole",
				func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ int64, _ workbench_mod.WorkbenchMemberRole) ([]*workbench_mod.DaoWorkbenchMember, error) {
					return []*workbench_mod.DaoWorkbenchMember{}, nil
				})
			customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.IdentityRepoImpl{}), "AddAuditLog",
				func(_ *rpc.IdentityRepoImpl, _ context.Context, _ int64, _ int64, _ interface{}) error {
					return nil
				})
		}

		Convey("same-company admin IDs succeed", func() {
			customStub.CustomPatchReset()
			defer customStub.CustomPatchReset()

			svc := &Service{
				workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
				identity:     &rpc.IdentityRepoImpl{},
			}
			patchCommon(svc, compID)

			customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.IdentityRepoImpl{}), "GetUsersInfo",
				func(_ *rpc.IdentityRepoImpl, _ context.Context, corpID int64, userIDs []int64, _ []string) ([]*wpsplus_mod.CorpUser, error) {
					So(corpID, ShouldEqual, compID)
					So(userIDs, ShouldResemble, []int64{adminUID})
					return []*wpsplus_mod.CorpUser{{ID: adminUID, CorpID: compID, Name: "admin"}}, nil
				})
			customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.IdentityRepoImpl{}), "BatchGetUserInfoByWoaUids",
				func(_ *rpc.IdentityRepoImpl, _ context.Context, ids []int64) ([]*userv3.UserInfo, error) {
					return []*userv3.UserInfo{{Id: ids[0], Name: "admin"}}, nil
				})
			updateCalled := false
			customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "updateWorkbenchMembers",
				func(_ *Service, _ context.Context, cID, wID int64, members []*workbench_mod.RequestWorkbenchMember, role workbench_mod.WorkbenchMemberRole) error {
					updateCalled = true
					So(cID, ShouldEqual, compID)
					So(wID, ShouldEqual, workbenchID)
					So(role, ShouldEqual, workbench_mod.WorkbenchMemberRoleAdmin)
					So(len(members), ShouldEqual, 1)
					So(members[0].Id, ShouldEqual, adminUID)
					return nil
				})

			err := svc.UpdateCustomWorkbenchAdmins(context.Background(), compID, userID, workbenchID, &workbench_mod.RequestUpdateCustomWorkbenchAdmins{
				Admins: []*workbench_mod.RequestWorkbenchMember{
					{Id: adminUID, Type: workbench_mod.WorkbenchMemberTypeUser},
				},
			})
			So(err, ShouldBeNil)
			So(updateCalled, ShouldBeTrue)
		})

		Convey("partner-organization admin ID is rejected", func() {
			customStub.CustomPatchReset()
			defer customStub.CustomPatchReset()

			svc := &Service{
				workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
				identity:     &rpc.IdentityRepoImpl{},
			}
			patchCommon(svc, compID)

			customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.IdentityRepoImpl{}), "GetUsersInfo",
				func(_ *rpc.IdentityRepoImpl, _ context.Context, _ int64, _ []int64, _ []string) ([]*wpsplus_mod.CorpUser, error) {
					return []*wpsplus_mod.CorpUser{}, nil
				})
			updateCalled := false
			customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "updateWorkbenchMembers",
				func(_ *Service, _ context.Context, _ int64, _ int64, _ []*workbench_mod.RequestWorkbenchMember, _ workbench_mod.WorkbenchMemberRole) error {
					updateCalled = true
					return nil
				})

			err := svc.UpdateCustomWorkbenchAdmins(context.Background(), compID, userID, workbenchID, &workbench_mod.RequestUpdateCustomWorkbenchAdmins{
				Admins: []*workbench_mod.RequestWorkbenchMember{
					{Id: partnerUID, Type: workbench_mod.WorkbenchMemberTypeUser},
				},
			})
			So(libErr.Is(err, admin.ErrUserNotBelongToCorp), ShouldBeTrue)
			So(updateCalled, ShouldBeFalse)
		})

		Convey("unrelated-company admin ID is rejected", func() {
			customStub.CustomPatchReset()
			defer customStub.CustomPatchReset()

			svc := &Service{
				workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
				identity:     &rpc.IdentityRepoImpl{},
			}
			patchCommon(svc, compID)

			customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.IdentityRepoImpl{}), "GetUsersInfo",
				func(_ *rpc.IdentityRepoImpl, _ context.Context, _ int64, _ []int64, _ []string) ([]*wpsplus_mod.CorpUser, error) {
					return []*wpsplus_mod.CorpUser{}, nil
				})
			updateCalled := false
			customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "updateWorkbenchMembers",
				func(_ *Service, _ context.Context, _ int64, _ int64, _ []*workbench_mod.RequestWorkbenchMember, _ workbench_mod.WorkbenchMemberRole) error {
					updateCalled = true
					return nil
				})

			err := svc.UpdateCustomWorkbenchAdmins(context.Background(), compID, userID, workbenchID, &workbench_mod.RequestUpdateCustomWorkbenchAdmins{
				Admins: []*workbench_mod.RequestWorkbenchMember{
					{Id: foreignUID, Type: workbench_mod.WorkbenchMemberTypeUser},
				},
			})
			So(libErr.Is(err, admin.ErrUserNotBelongToCorp), ShouldBeTrue)
			So(updateCalled, ShouldBeFalse)
		})

		Convey("workbench comp_id mismatch is rejected", func() {
			customStub.CustomPatchReset()
			defer customStub.CustomPatchReset()

			svc := &Service{
				workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
				identity:     &rpc.IdentityRepoImpl{},
			}
			patchCommon(svc, 999)

			updateCalled := false
			customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "updateWorkbenchMembers",
				func(_ *Service, _ context.Context, _ int64, _ int64, _ []*workbench_mod.RequestWorkbenchMember, _ workbench_mod.WorkbenchMemberRole) error {
					updateCalled = true
					return nil
				})

			err := svc.UpdateCustomWorkbenchAdmins(context.Background(), compID, userID, workbenchID, &workbench_mod.RequestUpdateCustomWorkbenchAdmins{
				Admins: []*workbench_mod.RequestWorkbenchMember{
					{Id: adminUID, Type: workbench_mod.WorkbenchMemberTypeUser},
				},
			})
			So(err, ShouldEqual, ErrWorkbenchNotMatchCompanyID)
			So(updateCalled, ShouldBeFalse)
		})
	})
}

func TestService_GetCustomWorkbenchAdmins_DirtyDataReadable(t *testing.T) {
	Convey("GET admins returns dirty unrelated-company members", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		const (
			workbenchID int64 = 9002
			dirtyUID    int64 = 4001
		)
		svc := &Service{
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
			identity:     &rpc.IdentityRepoImpl{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchMembersByRole",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, id int64, role workbench_mod.WorkbenchMemberRole) ([]*workbench_mod.DaoWorkbenchMember, error) {
				So(id, ShouldEqual, workbenchID)
				So(role, ShouldEqual, workbench_mod.WorkbenchMemberRoleAdmin)
				return []*workbench_mod.DaoWorkbenchMember{
					{
						WorkbenchId: workbenchID,
						MemberId:    dirtyUID,
						MemberType:  workbench_mod.WorkbenchMemberTypeUser,
						Role:        workbench_mod.WorkbenchMemberRoleAdmin,
					},
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "formatWorkbenchMembers",
			func(_ *Service, _ context.Context, members []*workbench_mod.DaoWorkbenchMember) ([]*workbench_mod.ResponseWorkbenchMember, error) {
				So(len(members), ShouldEqual, 1)
				So(members[0].MemberId, ShouldEqual, dirtyUID)
				return []*workbench_mod.ResponseWorkbenchMember{
					{Id: "4001", Name: "dirty-admin", Type: workbench_mod.WorkbenchMemberTypeUser, Role: workbench_mod.WorkbenchMemberRoleAdmin},
				}, nil
			})

		resp, err := svc.GetCustomWorkbenchAdmins(context.Background(), 100, 1, workbenchID)
		So(err, ShouldBeNil)
		So(resp, ShouldNotBeNil)
		So(len(resp.Admins), ShouldEqual, 1)
		So(resp.Admins[0].Id, ShouldEqual, "4001")
		So(resp.Admins[0].Name, ShouldEqual, "dirty-admin")
	})
}

func TestService_countOwnedActiveUserWorkbenches(t *testing.T) {
	Convey("countOwnedActiveUserWorkbenches should count owner member workbenches by dimension and status", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getUserOwnerWorkbenchSet",
			func(_ *Service, _ context.Context, _, _ int64) (map[int64]bool, error) {
				return map[int64]bool{101: true, 102: true, 103: true}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchByIDs",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ []int64) ([]*workbench_mod.DaoWorkbench, error) {
				return []*workbench_mod.DaoWorkbench{
					{WorkbenchId: 101, WorkbenchDimension: workbench_mod.WorkbenchDimensionUser, Status: workbench_mod.WorkbenchStatusActive, CreatorID: 0},
					{WorkbenchId: 102, WorkbenchDimension: workbench_mod.WorkbenchDimensionUser, Status: workbench_mod.WorkbenchStatusDeleted, CreatorID: 201},
					{WorkbenchId: 103, WorkbenchDimension: workbench_mod.WorkbenchDimensionCompany, Status: workbench_mod.WorkbenchStatusActive, CreatorID: 201},
				}, nil
			})

		count, err := svc.countOwnedActiveUserWorkbenches(context.Background(), 100, 201)
		So(err, ShouldBeNil)
		So(count, ShouldEqual, 1)
	})
}

func TestService_AssertCanCreateUserWorkbench(t *testing.T) {
	Convey("AssertCanCreateUserWorkbench should reject when count reaches limit", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{}
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "countOwnedActiveUserWorkbenches",
			func(_ *Service, _ context.Context, _, _ int64) (int, error) {
				return workbench_mod.MaxUserWorkbenchCount, nil
			})

		err := svc.AssertCanCreateUserWorkbench(context.Background(), 100, 201)
		So(errorResult(err), ShouldEqual, ErrUserWorkbenchCountLimit.Result)
	})

	Convey("AssertCanCreateUserWorkbench should pass when count below limit", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{}
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "countOwnedActiveUserWorkbenches",
			func(_ *Service, _ context.Context, _, _ int64) (int, error) {
				return workbench_mod.MaxUserWorkbenchCount - 1, nil
			})

		err := svc.AssertCanCreateUserWorkbench(context.Background(), 100, 201)
		So(err, ShouldBeNil)
	})
}

func TestService_CreateBlankUserWorkbench_CountLimit(t *testing.T) {
	Convey("CreateBlankUserWorkbench should reject when user workbench count reaches limit", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			setting: &rpc.WorkspaceSettingRepoImpl{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "GetUserWorkspaceSwitch",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "WithUserWorkbenchCreateLock",
			func(_ *Service, _ context.Context, _, _ int64, fn func() error) error {
				return fn()
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "AssertCanCreateUserWorkbench",
			func(_ *Service, _ context.Context, _, _ int64) error {
				return ErrUserWorkbenchCountLimit
			})

		_, err := svc.CreateBlankUserWorkbench(context.Background(), 100, 201)
		So(errorResult(err), ShouldEqual, ErrUserWorkbenchCountLimit.Result)
	})
}

func Test_buildUserWorkbenchShareActionKey(t *testing.T) {
	Convey("buildUserWorkbenchShareActionKey should match event stream payload format", t, func() {
		acceptKey, acceptKeyBase64, err := buildUserWorkbenchShareActionKey(101, "accept")
		So(err, ShouldBeNil)
		So(acceptKey, ShouldEqual, `{"share_id":"101","action":"accept"}`)
		So(acceptKeyBase64, ShouldEqual, base64.StdEncoding.EncodeToString([]byte(acceptKey)))

		ignoreKey, ignoreKeyBase64, err := buildUserWorkbenchShareActionKey(101, "ignore")
		So(err, ShouldBeNil)
		So(ignoreKey, ShouldEqual, `{"share_id":"101","action":"ignore"}`)
		So(ignoreKeyBase64, ShouldEqual, base64.StdEncoding.EncodeToString([]byte(ignoreKey)))
	})
}

func Test_buildUserWorkbenchShareApproveEventParams(t *testing.T) {
	Convey("buildUserWorkbenchShareApproveEventParams should include all required fields", t, func() {
		params, err := buildUserWorkbenchShareApproveEventParams(101, 287165072, 659091966, "张三", "abc")
		So(err, ShouldBeNil)
		So(params["topic"], ShouldEqual, userWorkbenchShareApproveEventTopic)
		So(params["company_id"], ShouldEqual, "659091966")
		So(params["user_id"], ShouldEqual, "287165072")
		So(params["sharer_name"], ShouldEqual, "张三")
		So(params["workbench_name"], ShouldEqual, "abc")
		So(params["accept_key"], ShouldEqual, `{"share_id":"101","action":"accept"}`)
		So(params["ignore_key"], ShouldEqual, `{"share_id":"101","action":"ignore"}`)
		So(params["accept_key_base64"], ShouldEqual, "eyJzaGFyZV9pZCI6IjEwMSIsImFjdGlvbiI6ImFjY2VwdCJ9")
		So(params["ignore_key_base64"], ShouldEqual, "eyJzaGFyZV9pZCI6IjEwMSIsImFjdGlvbiI6Imlnbm9yZSJ9")
	})
}

func Test_isUserWorkbenchOwnerHelpers(t *testing.T) {
	Convey("owner helpers should prefer member role=owner and fallback to workbench.creator", t, func() {
		userId := int64(201)
		allMembers := []*workbench_mod.DaoWorkbenchMember{
			{MemberId: userId, MemberType: workbench_mod.WorkbenchMemberTypeUser, Role: workbench_mod.WorkbenchMemberRoleOwner},
			{MemberId: userId, MemberType: workbench_mod.WorkbenchMemberTypeUser, Role: workbench_mod.WorkbenchMemberRoleMember},
		}
		ownerUserIds := buildUserWorkbenchOwnerUserIds(allMembers)
		workbench := &workbench_mod.DaoWorkbench{CreatorID: 0, WorkbenchDimension: workbench_mod.WorkbenchDimensionUser}

		So(isUserWorkbenchOwner(workbench, userId, ownerUserIds), ShouldBeTrue)
		So(isUserWorkbenchMemberOwner(userId, workbench_mod.WorkbenchMemberTypeUser, workbench, ownerUserIds), ShouldBeTrue)

		blankWorkbench := &workbench_mod.DaoWorkbench{CreatorID: 0}
		So(isUserWorkbenchOwner(blankWorkbench, userId, map[int64]struct{}{}), ShouldBeFalse)
		So(isUserWorkbenchMemberOwner(userId, workbench_mod.WorkbenchMemberTypeUser, blankWorkbench, map[int64]struct{}{}), ShouldBeFalse)

		creatorWorkbench := &workbench_mod.DaoWorkbench{CreatorID: userId}
		So(isUserWorkbenchOwner(creatorWorkbench, userId, map[int64]struct{}{}), ShouldBeTrue)
		So(isUserWorkbenchMemberOwner(userId, workbench_mod.WorkbenchMemberTypeUser, creatorWorkbench, map[int64]struct{}{}), ShouldBeTrue)
	})
}

func TestService_fillUserWorkbenchBriefsIsInitialized(t *testing.T) {
	Convey("should set is_initialized by formal content existence", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetExistingCustomWorkbenchContentIDs",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, ids []int64, _ workbench_mod.WorkbenchDraft) (map[int64]struct{}, error) {
				out := make(map[int64]struct{})
				for _, id := range ids {
					if id == 2001 {
						out[id] = struct{}{}
					}
				}
				return out, nil
			})

		briefs := []*workbench_mod.ResponseWorkbenchBrief{
			{Id: 2001, Name: "已初始化"},
			{Id: 9001, Name: "未初始化"},
		}
		err := svc.fillUserWorkbenchBriefsIsInitialized(context.Background(), briefs)
		So(err, ShouldBeNil)
		So(briefs[0].IsInitialized, ShouldNotBeNil)
		So(*briefs[0].IsInitialized, ShouldBeTrue)
		So(briefs[1].IsInitialized, ShouldNotBeNil)
		So(*briefs[1].IsInitialized, ShouldBeFalse)

		filtered := filterInitializedUserWorkbenchBriefs(briefs)
		So(len(filtered), ShouldEqual, 1)
		So(filtered[0].Id, ShouldEqual, int64(2001))
	})
}

func TestService_filterInitializedUserWorkbenchSettingItems(t *testing.T) {
	Convey("should drop setting items without formal content", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetExistingCustomWorkbenchContentIDs",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, ids []int64, _ workbench_mod.WorkbenchDraft) (map[int64]struct{}, error) {
				out := make(map[int64]struct{})
				for _, id := range ids {
					if id == 2001 {
						out[id] = struct{}{}
					}
				}
				return out, nil
			})

		items := []*workbench_mod.UserWorkbenchSettingItem{
			{ID: 2001, Name: "已初始化"},
			{ID: 9001, Name: "未初始化"},
		}
		filtered, err := svc.filterInitializedUserWorkbenchSettingItems(context.Background(), items)
		So(err, ShouldBeNil)
		So(len(filtered), ShouldEqual, 1)
		So(filtered[0].ID, ShouldEqual, int64(2001))
	})
}

func TestService_buildUserWorkbenchSettingItems_SharerName(t *testing.T) {
	Convey("should fill sharer_name for shared workbenches", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			workbenchDao:          &cwdao.CustomWorkbenchDaoDaoImpl{},
			userWorkbenchShareDao: &cwdao.UserWorkbenchShareDaoImpl{},
			identity:              &rpc.IdentityRepoImpl{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.UserWorkbenchShareDaoImpl{}), "GetUserWorkbenchSharesByTargetUser",
			func(_ *cwdao.UserWorkbenchShareDaoImpl, _ context.Context, _, _ int64, _ []workbench_mod.WorkbenchShareStatus) ([]*workbench_mod.DaoWorkbenchShare, error) {
				return []*workbench_mod.DaoWorkbenchShare{
					{Id: 11, WorkbenchId: 9001, SharerId: 10086, Status: workbench_mod.ShareStatusAccepted},
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchByIDs",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ []int64) ([]*workbench_mod.DaoWorkbench, error) {
				return []*workbench_mod.DaoWorkbench{
					{WorkbenchId: 2001, Name: "我的工作台", WorkbenchDimension: workbench_mod.WorkbenchDimensionUser, Status: workbench_mod.WorkbenchStatusActive, CreatorID: 2},
					{WorkbenchId: 9001, Name: "共享工作台", WorkbenchDimension: workbench_mod.WorkbenchDimensionUser, Status: workbench_mod.WorkbenchStatusActive, CreatorID: 10086},
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.IdentityRepoImpl{}), "BatchGetUserInfoMapByWoaUids",
			func(_ *rpc.IdentityRepoImpl, _ context.Context, _ []int64) (map[int64]*userv3.UserInfo, error) {
				return map[int64]*userv3.UserInfo{
					10086: {Name: "张三"},
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GetCustomWorkbenchsOrderWithCache",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ workbench_mod.WorkbenchOrderClientType) (*workbench_mod.WorkbenchUserOrderAndVisibleCache, error) {
				return &workbench_mod.WorkbenchUserOrderAndVisibleCache{}, nil
			})

		items := svc.buildUserWorkbenchSettingItems(context.Background(), 1, 2, &pkg.Device{Platform: "pc"},
			[]*workbench_mod.WorkbenchItem{
				{ID: 2001, Name: "我的工作台", IsHidden: workbench_mod.WorkbenchVisibleShow},
				{ID: 9001, Name: "共享工作台", IsHidden: workbench_mod.WorkbenchVisibleShow},
			},
			map[int64]bool{2001: true},
		)
		So(len(items), ShouldEqual, 2)
		So(items[0].IsOwner, ShouldBeTrue)
		So(items[0].SharerName, ShouldEqual, "")
		So(items[1].IsShared, ShouldBeTrue)
		So(items[1].SharerName, ShouldEqual, "张三")
	})
}

func TestService_mergeAcceptedSharedUserWorkbenchBriefs(t *testing.T) {
	Convey("should append accepted shared workbench missing from briefs", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			workbenchDao:          &cwdao.CustomWorkbenchDaoDaoImpl{},
			userWorkbenchShareDao: &cwdao.UserWorkbenchShareDaoImpl{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.UserWorkbenchShareDaoImpl{}), "GetUserWorkbenchSharesByTargetUser",
			func(_ *cwdao.UserWorkbenchShareDaoImpl, _ context.Context, _, _ int64, _ []workbench_mod.WorkbenchShareStatus) ([]*workbench_mod.DaoWorkbenchShare, error) {
				return []*workbench_mod.DaoWorkbenchShare{
					{Id: 11, WorkbenchId: 9001, SharerId: 10086, Status: workbench_mod.ShareStatusAccepted},
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GetCustomWorkbenchsOrderWithCache",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ workbench_mod.WorkbenchOrderClientType) (*workbench_mod.WorkbenchUserOrderAndVisibleCache, error) {
				return &workbench_mod.WorkbenchUserOrderAndVisibleCache{VisibleMap: map[int64]workbench_mod.WorkbenchVisibleType{}}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchByIDs",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ []int64) ([]*workbench_mod.DaoWorkbench, error) {
				return []*workbench_mod.DaoWorkbench{
					{
						WorkbenchId:        9001,
						Name:               "共享工作台",
						Status:             workbench_mod.WorkbenchStatusActive,
						WorkbenchDimension: workbench_mod.WorkbenchDimensionUser,
						Ctime:              conf.DefaultCustomWorkbenchCutoffTimeline + 1,
						Utime:              10,
						CreatorID:          10086,
					},
					{
						WorkbenchId:        2001,
						Name:               "我的工作台",
						Status:             workbench_mod.WorkbenchStatusActive,
						WorkbenchDimension: workbench_mod.WorkbenchDimensionUser,
						CreatorID:          2,
					},
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getVisitedWorkbenchSet",
			func(_ *Service, _ context.Context, _ int64, _ []int64) (map[int64]bool, error) {
				return map[int64]bool{}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "IsWorkbenchVisible",
			func(_ *Service, _ context.Context, _ *workbench_mod.DaoWorkbench, _ *pkg.Device) bool {
				return true
			})

		got, err := svc.mergeAcceptedSharedUserWorkbenchBriefs(context.Background(), 1, 2, &pkg.Device{Platform: "pc"},
			[]*workbench_mod.ResponseWorkbenchBrief{{Id: 2001, Name: "我的工作台", IsOwner: true}},
			map[int64]bool{2001: true}, true)
		So(err, ShouldBeNil)
		So(len(got), ShouldEqual, 2)
		// 均无用户排序记录时按创建时间降序：9001(ctime 更大) 在前
		So(got[0].Id, ShouldEqual, int64(9001))
		So(got[0].Name, ShouldEqual, "共享工作台")
		So(got[0].IsOwner, ShouldBeFalse)
		So(got[0].IsShared, ShouldBeTrue)
		So(got[0].ShareId, ShouldEqual, int64(11))
		So(got[0].ShareStatus, ShouldEqual, workbench_mod.UserWorkbenchShareDisplayActive)
		So(got[1].Id, ShouldEqual, int64(2001))
	})

	Convey("should skip when shared workbench already present and fill share fields", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			workbenchDao:          &cwdao.CustomWorkbenchDaoDaoImpl{},
			userWorkbenchShareDao: &cwdao.UserWorkbenchShareDaoImpl{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.UserWorkbenchShareDaoImpl{}), "GetUserWorkbenchSharesByTargetUser",
			func(_ *cwdao.UserWorkbenchShareDaoImpl, _ context.Context, _, _ int64, _ []workbench_mod.WorkbenchShareStatus) ([]*workbench_mod.DaoWorkbenchShare, error) {
				return []*workbench_mod.DaoWorkbenchShare{
					{Id: 11, WorkbenchId: 9001, SharerId: 10086, Status: workbench_mod.ShareStatusAccepted},
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchByIDs",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ []int64) ([]*workbench_mod.DaoWorkbench, error) {
				return []*workbench_mod.DaoWorkbench{
					{WorkbenchId: 9001, Name: "共享工作台", Status: workbench_mod.WorkbenchStatusActive, WorkbenchDimension: workbench_mod.WorkbenchDimensionUser, CreatorID: 10086},
				}, nil
			})

		got, err := svc.mergeAcceptedSharedUserWorkbenchBriefs(context.Background(), 1, 2, &pkg.Device{Platform: "pc"},
			[]*workbench_mod.ResponseWorkbenchBrief{{Id: 9001, Name: "共享工作台"}},
			map[int64]bool{}, true)
		So(err, ShouldBeNil)
		So(len(got), ShouldEqual, 1)
		So(got[0].IsShared, ShouldBeTrue)
		So(got[0].ShareStatus, ShouldEqual, workbench_mod.UserWorkbenchShareDisplayActive)
		So(got[0].ShareId, ShouldEqual, int64(11))
	})

	Convey("should skip hidden accepted shared workbench", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			workbenchDao:          &cwdao.CustomWorkbenchDaoDaoImpl{},
			userWorkbenchShareDao: &cwdao.UserWorkbenchShareDaoImpl{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.UserWorkbenchShareDaoImpl{}), "GetUserWorkbenchSharesByTargetUser",
			func(_ *cwdao.UserWorkbenchShareDaoImpl, _ context.Context, _, _ int64, _ []workbench_mod.WorkbenchShareStatus) ([]*workbench_mod.DaoWorkbenchShare, error) {
				return []*workbench_mod.DaoWorkbenchShare{
					{Id: 11, WorkbenchId: 9001, Status: workbench_mod.ShareStatusAccepted},
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GetCustomWorkbenchsOrderWithCache",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ workbench_mod.WorkbenchOrderClientType) (*workbench_mod.WorkbenchUserOrderAndVisibleCache, error) {
				return &workbench_mod.WorkbenchUserOrderAndVisibleCache{
					VisibleMap: map[int64]workbench_mod.WorkbenchVisibleType{
						9001: workbench_mod.WorkbenchVisibleHidden,
					},
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchByIDs",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ []int64) ([]*workbench_mod.DaoWorkbench, error) {
				return []*workbench_mod.DaoWorkbench{
					{
						WorkbenchId:        9001,
						Name:               "共享工作台",
						Status:             workbench_mod.WorkbenchStatusActive,
						WorkbenchDimension: workbench_mod.WorkbenchDimensionUser,
					},
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getVisitedWorkbenchSet",
			func(_ *Service, _ context.Context, _ int64, _ []int64) (map[int64]bool, error) {
				return map[int64]bool{}, nil
			})

		got, err := svc.mergeAcceptedSharedUserWorkbenchBriefs(context.Background(), 1, 2, &pkg.Device{Platform: "pc"}, nil, map[int64]bool{}, true)
		So(err, ShouldBeNil)
		So(len(got), ShouldEqual, 0)
	})

	Convey("should skip hidden invalid shared workbench", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			workbenchDao:          &cwdao.CustomWorkbenchDaoDaoImpl{},
			userWorkbenchShareDao: &cwdao.UserWorkbenchShareDaoImpl{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.UserWorkbenchShareDaoImpl{}), "GetUserWorkbenchSharesByTargetUser",
			func(_ *cwdao.UserWorkbenchShareDaoImpl, _ context.Context, _, _ int64, statuses []workbench_mod.WorkbenchShareStatus) ([]*workbench_mod.DaoWorkbenchShare, error) {
				So(len(statuses), ShouldEqual, 2)
				return []*workbench_mod.DaoWorkbenchShare{
					{Id: 22, WorkbenchId: 9002, SharerId: 10086, Status: workbench_mod.ShareStatusInvalid},
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GetCustomWorkbenchsOrderWithCache",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ workbench_mod.WorkbenchOrderClientType) (*workbench_mod.WorkbenchUserOrderAndVisibleCache, error) {
				return &workbench_mod.WorkbenchUserOrderAndVisibleCache{
					VisibleMap: map[int64]workbench_mod.WorkbenchVisibleType{
						9002: workbench_mod.WorkbenchVisibleHidden,
					},
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchByIDs",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ []int64) ([]*workbench_mod.DaoWorkbench, error) {
				return []*workbench_mod.DaoWorkbench{
					{
						WorkbenchId:        9002,
						Name:               "已失效共享台",
						Status:             workbench_mod.WorkbenchStatusDeleted,
						WorkbenchDimension: workbench_mod.WorkbenchDimensionUser,
						CreatorID:          10086,
						Utime:              20,
					},
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getVisitedWorkbenchSet",
			func(_ *Service, _ context.Context, _ int64, _ []int64) (map[int64]bool, error) {
				return map[int64]bool{}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "IsWorkbenchVisible",
			func(_ *Service, _ context.Context, _ *workbench_mod.DaoWorkbench, _ *pkg.Device) bool {
				return true
			})

		got, err := svc.mergeAcceptedSharedUserWorkbenchBriefs(context.Background(), 1, 2, &pkg.Device{Platform: "pc"},
			[]*workbench_mod.ResponseWorkbenchBrief{{Id: 2001, Name: "我的工作台", IsOwner: true}},
			map[int64]bool{2001: true}, true)
		So(err, ShouldBeNil)
		So(len(got), ShouldEqual, 1)
		So(got[0].Id, ShouldEqual, int64(2001))
	})

	Convey("should append non-hidden invalid shared workbench", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			workbenchDao:          &cwdao.CustomWorkbenchDaoDaoImpl{},
			userWorkbenchShareDao: &cwdao.UserWorkbenchShareDaoImpl{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.UserWorkbenchShareDaoImpl{}), "GetUserWorkbenchSharesByTargetUser",
			func(_ *cwdao.UserWorkbenchShareDaoImpl, _ context.Context, _, _ int64, _ []workbench_mod.WorkbenchShareStatus) ([]*workbench_mod.DaoWorkbenchShare, error) {
				return []*workbench_mod.DaoWorkbenchShare{
					{Id: 22, WorkbenchId: 9002, SharerId: 10086, Status: workbench_mod.ShareStatusInvalid},
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GetCustomWorkbenchsOrderWithCache",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ workbench_mod.WorkbenchOrderClientType) (*workbench_mod.WorkbenchUserOrderAndVisibleCache, error) {
				return &workbench_mod.WorkbenchUserOrderAndVisibleCache{VisibleMap: map[int64]workbench_mod.WorkbenchVisibleType{}}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchByIDs",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ []int64) ([]*workbench_mod.DaoWorkbench, error) {
				return []*workbench_mod.DaoWorkbench{
					{
						WorkbenchId:        2001,
						Name:               "我的工作台",
						Status:             workbench_mod.WorkbenchStatusActive,
						WorkbenchDimension: workbench_mod.WorkbenchDimensionUser,
						CreatorID:          2,
						Ctime:              10,
					},
					{
						WorkbenchId:        9002,
						Name:               "已失效共享台",
						Status:             workbench_mod.WorkbenchStatusDeleted,
						WorkbenchDimension: workbench_mod.WorkbenchDimensionUser,
						CreatorID:          10086,
						Ctime:              20,
						Utime:              20,
					},
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getVisitedWorkbenchSet",
			func(_ *Service, _ context.Context, _ int64, _ []int64) (map[int64]bool, error) {
				return map[int64]bool{}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "IsWorkbenchVisible",
			func(_ *Service, _ context.Context, _ *workbench_mod.DaoWorkbench, _ *pkg.Device) bool {
				return true
			})

		got, err := svc.mergeAcceptedSharedUserWorkbenchBriefs(context.Background(), 1, 2, &pkg.Device{Platform: "pc"},
			[]*workbench_mod.ResponseWorkbenchBrief{{Id: 2001, Name: "我的工作台", IsOwner: true}},
			map[int64]bool{2001: true}, true)
		So(err, ShouldBeNil)
		So(len(got), ShouldEqual, 2)
		// 均无用户排序时按创建时间降序：9002(ctime=20) 在前
		So(got[0].Id, ShouldEqual, int64(9002))
		So(got[0].IsShared, ShouldBeTrue)
		So(got[0].ShareId, ShouldEqual, int64(22))
		So(got[0].ShareStatus, ShouldEqual, workbench_mod.UserWorkbenchShareDisplayInvalid)
		So(got[1].Id, ShouldEqual, int64(2001))
	})

	Convey("accepted + inactive workbench should append as invalid display status", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			workbenchDao:          &cwdao.CustomWorkbenchDaoDaoImpl{},
			userWorkbenchShareDao: &cwdao.UserWorkbenchShareDaoImpl{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.UserWorkbenchShareDaoImpl{}), "GetUserWorkbenchSharesByTargetUser",
			func(_ *cwdao.UserWorkbenchShareDaoImpl, _ context.Context, _, _ int64, _ []workbench_mod.WorkbenchShareStatus) ([]*workbench_mod.DaoWorkbenchShare, error) {
				return []*workbench_mod.DaoWorkbenchShare{
					{Id: 33, WorkbenchId: 9003, Status: workbench_mod.ShareStatusAccepted},
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "GetCustomWorkbenchsOrderWithCache",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ workbench_mod.WorkbenchOrderClientType) (*workbench_mod.WorkbenchUserOrderAndVisibleCache, error) {
				return &workbench_mod.WorkbenchUserOrderAndVisibleCache{VisibleMap: map[int64]workbench_mod.WorkbenchVisibleType{}}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchByIDs",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, _ []int64) ([]*workbench_mod.DaoWorkbench, error) {
				return []*workbench_mod.DaoWorkbench{
					{
						WorkbenchId:        9003,
						Name:               "已停用共享台",
						Status:             workbench_mod.WorkbenchStatusInactive,
						WorkbenchDimension: workbench_mod.WorkbenchDimensionUser,
						CreatorID:          10086,
					},
				}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getVisitedWorkbenchSet",
			func(_ *Service, _ context.Context, _ int64, _ []int64) (map[int64]bool, error) {
				return map[int64]bool{}, nil
			})

		got, err := svc.mergeAcceptedSharedUserWorkbenchBriefs(context.Background(), 1, 2, &pkg.Device{Platform: "pc"}, nil, map[int64]bool{}, true)
		So(err, ShouldBeNil)
		So(len(got), ShouldEqual, 1)
		So(got[0].ShareStatus, ShouldEqual, workbench_mod.UserWorkbenchShareDisplayInvalid)
		So(got[0].ShareId, ShouldEqual, int64(33))
	})
}

func Test_calcUserWorkbenchShareDisplayStatus(t *testing.T) {
	Convey("accepted + active workbench should be active display status", t, func() {
		share := &workbench_mod.DaoWorkbenchShare{Status: workbench_mod.ShareStatusAccepted}
		wb := &workbench_mod.DaoWorkbench{Status: workbench_mod.WorkbenchStatusActive}
		So(calcUserWorkbenchShareDisplayStatus(share, wb), ShouldEqual, workbench_mod.UserWorkbenchShareDisplayActive)
	})

	Convey("accepted + inactive workbench should be invalid display status", t, func() {
		share := &workbench_mod.DaoWorkbenchShare{Status: workbench_mod.ShareStatusAccepted}
		wb := &workbench_mod.DaoWorkbench{Status: workbench_mod.WorkbenchStatusInactive}
		So(calcUserWorkbenchShareDisplayStatus(share, wb), ShouldEqual, workbench_mod.UserWorkbenchShareDisplayInvalid)
	})

	Convey("invalid share should be invalid display status", t, func() {
		share := &workbench_mod.DaoWorkbenchShare{Status: workbench_mod.ShareStatusInvalid}
		wb := &workbench_mod.DaoWorkbench{Status: workbench_mod.WorkbenchStatusActive}
		So(calcUserWorkbenchShareDisplayStatus(share, wb), ShouldEqual, workbench_mod.UserWorkbenchShareDisplayInvalid)
	})
}

func TestService_applyWorkbenchHiddenStates(t *testing.T) {
	Convey("should update visibility by workbench id without full replace", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{}
		calls := map[int64]bool{}
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "setWorkbenchVisibility",
			func(_ *Service, _ context.Context, _, _ int64, workbenchID int64, visible bool) error {
				calls[workbenchID] = visible
				return nil
			})

		err := svc.applyWorkbenchHiddenStates(context.Background(), 1, 2, map[int64]bool{
			1001: true,
			1002: false,
			0:    true,
		})
		So(err, ShouldBeNil)
		So(calls[1001], ShouldBeFalse)
		So(calls[1002], ShouldBeTrue)
		_, touchedZero := calls[0]
		So(touchedZero, ShouldBeFalse)
	})
}

func TestService_handleUserSortAndVisibleUpdate_PartialWrite(t *testing.T) {
	Convey("should only replace user-dimension orders and touched visibility", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchByIDs",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, ids []int64) ([]*workbench_mod.DaoWorkbench, error) {
				res := make([]*workbench_mod.DaoWorkbench, 0, len(ids))
				for _, id := range ids {
					res = append(res, &workbench_mod.DaoWorkbench{
						WorkbenchId:        id,
						CompId:             1,
						Status:             workbench_mod.WorkbenchStatusActive,
						WorkbenchDimension: workbench_mod.WorkbenchDimensionUser,
						DisplayClient:      int64(workbench_mod.DisplayClientTypeAll),
					})
				}
				return res, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "ensureAtLeastOneWorkbenchVisibleAfterUserHide",
			func(_ *Service, _ context.Context, _, _ int64, _ *pkg.Device, _ map[int64]bool) error {
				return nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "collectDimensionOrderReplaceIDs",
			func(_ *Service, _ context.Context, _, _ int64, _ string, _, _ workbench_mod.WorkbenchOrderClientType, _ []*workbench_mod.DaoWorkbenchOrder) ([]int64, error) {
				return []int64{11, 12}, nil
			})

		var gotReplaceIDs []int64
		var gotOrders []*workbench_mod.DaoWorkbenchOrder
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "replaceWorkbenchOrdersByIDs",
			func(_ *Service, _ context.Context, _, _ int64, replaceIDs []int64, orders []*workbench_mod.DaoWorkbenchOrder) error {
				gotReplaceIDs = append([]int64(nil), replaceIDs...)
				gotOrders = orders
				return nil
			})
		gotHidden := map[int64]bool{}
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "applyWorkbenchHiddenStates",
			func(_ *Service, _ context.Context, _, _ int64, hiddenByID map[int64]bool) error {
				for k, v := range hiddenByID {
					gotHidden[k] = v
				}
				return nil
			})

		err := svc.handleUserSortAndVisibleUpdate(context.Background(), 1, 2, &workbench_mod.RequestUpdateUserWorkbenchsOrder{
			Orders: []workbench_mod.WorkbenchsOrder{
				{Id: 11, IsHidden: true},
				{Id: 12, IsHidden: false},
			},
		}, workbench_mod.WorkbenchClientTypePC, &pkg.Device{Platform: "pc"})
		So(err, ShouldBeNil)
		So(gotReplaceIDs, ShouldResemble, []int64{11, 12})
		So(len(gotOrders), ShouldEqual, 4) // pc + mobile
		So(gotHidden[11], ShouldBeTrue)
		So(gotHidden[12], ShouldBeFalse)
	})

	Convey("should reject before write when hide would leave no visible workbench", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchByIDs",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, ids []int64) ([]*workbench_mod.DaoWorkbench, error) {
				res := make([]*workbench_mod.DaoWorkbench, 0, len(ids))
				for _, id := range ids {
					res = append(res, &workbench_mod.DaoWorkbench{
						WorkbenchId:        id,
						CompId:             1,
						Status:             workbench_mod.WorkbenchStatusActive,
						WorkbenchDimension: workbench_mod.WorkbenchDimensionUser,
						DisplayClient:      int64(workbench_mod.DisplayClientTypeAll),
					})
				}
				return res, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "ensureAtLeastOneWorkbenchVisibleAfterUserHide",
			func(_ *Service, _ context.Context, _, _ int64, _ *pkg.Device, _ map[int64]bool) error {
				return errors.New("至少保留一个可见工作台")
			})
		replaceCalled := false
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "replaceWorkbenchOrdersByIDs",
			func(_ *Service, _ context.Context, _, _ int64, _ []int64, _ []*workbench_mod.DaoWorkbenchOrder) error {
				replaceCalled = true
				return nil
			})
		applyCalled := false
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "applyWorkbenchHiddenStates",
			func(_ *Service, _ context.Context, _, _ int64, _ map[int64]bool) error {
				applyCalled = true
				return nil
			})

		err := svc.handleUserSortAndVisibleUpdate(context.Background(), 1, 2, &workbench_mod.RequestUpdateUserWorkbenchsOrder{
			Orders: []workbench_mod.WorkbenchsOrder{
				{Id: 11, IsHidden: true},
			},
		}, workbench_mod.WorkbenchClientTypePC, &pkg.Device{Platform: "pc"})
		So(err, ShouldNotBeNil)
		So(err.Error(), ShouldContainSubstring, "至少保留一个可见工作台")
		So(replaceCalled, ShouldBeFalse)
		So(applyCalled, ShouldBeFalse)
	})
}

func TestService_ensureAtLeastOneWorkbenchVisibleAfterUserHide(t *testing.T) {
	Convey("should allow when request keeps one initialized member workbench visible", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			setting: &rpc.WorkspaceSettingRepoImpl{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "GetUserWorkspaceSwitch",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "batchUserWorkbenchInitializedSet",
			func(_ *Service, _ context.Context, ids []int64) (map[int64]struct{}, error) {
				out := make(map[int64]struct{}, len(ids))
				for _, id := range ids {
					if id == 2202 {
						out[id] = struct{}{}
					}
				}
				return out, nil
			})

		err := svc.ensureAtLeastOneWorkbenchVisibleAfterUserHide(context.Background(), 1, 2, &pkg.Device{Platform: "pc"}, map[int64]bool{
			2201: true,
			2202: false,
		})
		So(err, ShouldBeNil)
	})

	Convey("should not early-allow when request only keeps unfinished member visible", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			setting: &rpc.WorkspaceSettingRepoImpl{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "GetUserWorkspaceSwitch",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "batchUserWorkbenchInitializedSet",
			func(_ *Service, _ context.Context, ids []int64) (map[int64]struct{}, error) {
				return map[int64]struct{}{}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getDefaultWorkbenchIsHidden",
			func(_ *Service, _ context.Context, _, _ int64, _ *pkg.Device) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "queryWorkbenchSortSetting",
			func(_ *Service, _ context.Context, _ int64) (*settingv3.WorkbenchSortSetting, error) {
				return &settingv3.WorkbenchSortSetting{}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getUserWorkbenchOrders",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device, _ *settingv3.WorkbenchSortSetting, _ bool) ([]*workbench_mod.WorkbenchItem, map[int64]bool, map[int64]string, error) {
				return []*workbench_mod.WorkbenchItem{
						{ID: 1101, Name: "企业工作台", IsHidden: workbench_mod.WorkbenchVisibleHidden},
						{ID: 9001, Name: "半成品", IsHidden: workbench_mod.WorkbenchVisibleShow},
					},
					map[int64]bool{},
					map[int64]string{
						1101: workbench_mod.WorkbenchDimensionCompany,
						9001: workbench_mod.WorkbenchDimensionUser,
					},
					nil
			})

		err := svc.ensureAtLeastOneWorkbenchVisibleAfterUserHide(context.Background(), 1, 2, &pkg.Device{Platform: "pc"}, map[int64]bool{
			9001: false,
		})
		So(err, ShouldNotBeNil)
		So(err.Error(), ShouldContainSubstring, "至少保留一个可见工作台")
	})

	Convey("should allow when default workbench still visible", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			setting: &rpc.WorkspaceSettingRepoImpl{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "GetUserWorkspaceSwitch",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "batchUserWorkbenchInitializedSet",
			func(_ *Service, _ context.Context, ids []int64) (map[int64]struct{}, error) {
				return map[int64]struct{}{}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getDefaultWorkbenchIsHidden",
			func(_ *Service, _ context.Context, _, _ int64, _ *pkg.Device) (bool, error) {
				return false, nil
			})

		err := svc.ensureAtLeastOneWorkbenchVisibleAfterUserHide(context.Background(), 1, 2, &pkg.Device{Platform: "pc"}, map[int64]bool{
			2201: true,
			2202: true,
		})
		So(err, ShouldBeNil)
	})

	Convey("should allow when company workbench still visible after hiding all members", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			setting: &rpc.WorkspaceSettingRepoImpl{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "GetUserWorkspaceSwitch",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "batchUserWorkbenchInitializedSet",
			func(_ *Service, _ context.Context, ids []int64) (map[int64]struct{}, error) {
				out := make(map[int64]struct{}, len(ids))
				for _, id := range ids {
					out[id] = struct{}{}
				}
				return out, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getDefaultWorkbenchIsHidden",
			func(_ *Service, _ context.Context, _, _ int64, _ *pkg.Device) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "queryWorkbenchSortSetting",
			func(_ *Service, _ context.Context, _ int64) (*settingv3.WorkbenchSortSetting, error) {
				return &settingv3.WorkbenchSortSetting{}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getUserWorkbenchOrders",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device, _ *settingv3.WorkbenchSortSetting, _ bool) ([]*workbench_mod.WorkbenchItem, map[int64]bool, map[int64]string, error) {
				return []*workbench_mod.WorkbenchItem{
						{ID: 1101, Name: "企业工作台", IsHidden: workbench_mod.WorkbenchVisibleShow},
						{ID: 2201, Name: "成员工作台", IsHidden: workbench_mod.WorkbenchVisibleShow},
					},
					map[int64]bool{},
					map[int64]string{
						1101: workbench_mod.WorkbenchDimensionCompany,
						2201: workbench_mod.WorkbenchDimensionUser,
					},
					nil
			})

		err := svc.ensureAtLeastOneWorkbenchVisibleAfterUserHide(context.Background(), 1, 2, &pkg.Device{Platform: "pc"}, map[int64]bool{
			2201: true,
		})
		So(err, ShouldBeNil)
	})

	Convey("should allow when another initialized member not in request stays visible", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			setting: &rpc.WorkspaceSettingRepoImpl{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "GetUserWorkspaceSwitch",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "batchUserWorkbenchInitializedSet",
			func(_ *Service, _ context.Context, ids []int64) (map[int64]struct{}, error) {
				out := make(map[int64]struct{}, len(ids))
				for _, id := range ids {
					if id == 2201 || id == 2202 {
						out[id] = struct{}{}
					}
				}
				return out, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getDefaultWorkbenchIsHidden",
			func(_ *Service, _ context.Context, _, _ int64, _ *pkg.Device) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "queryWorkbenchSortSetting",
			func(_ *Service, _ context.Context, _ int64) (*settingv3.WorkbenchSortSetting, error) {
				return &settingv3.WorkbenchSortSetting{}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getUserWorkbenchOrders",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device, _ *settingv3.WorkbenchSortSetting, _ bool) ([]*workbench_mod.WorkbenchItem, map[int64]bool, map[int64]string, error) {
				return []*workbench_mod.WorkbenchItem{
						{ID: 1101, Name: "企业工作台", IsHidden: workbench_mod.WorkbenchVisibleHidden},
						{ID: 2201, Name: "成员工作台A", IsHidden: workbench_mod.WorkbenchVisibleShow},
						{ID: 2202, Name: "成员工作台B", IsHidden: workbench_mod.WorkbenchVisibleShow},
					},
					map[int64]bool{},
					map[int64]string{
						1101: workbench_mod.WorkbenchDimensionCompany,
						2201: workbench_mod.WorkbenchDimensionUser,
						2202: workbench_mod.WorkbenchDimensionUser,
					},
					nil
			})

		err := svc.ensureAtLeastOneWorkbenchVisibleAfterUserHide(context.Background(), 1, 2, &pkg.Device{Platform: "pc"}, map[int64]bool{
			2201: true,
		})
		So(err, ShouldBeNil)
	})

	Convey("should reject when default and company already hidden and request hides last members", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			setting: &rpc.WorkspaceSettingRepoImpl{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "GetUserWorkspaceSwitch",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "batchUserWorkbenchInitializedSet",
			func(_ *Service, _ context.Context, ids []int64) (map[int64]struct{}, error) {
				out := make(map[int64]struct{}, len(ids))
				for _, id := range ids {
					out[id] = struct{}{}
				}
				return out, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getDefaultWorkbenchIsHidden",
			func(_ *Service, _ context.Context, _, _ int64, _ *pkg.Device) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "queryWorkbenchSortSetting",
			func(_ *Service, _ context.Context, _ int64) (*settingv3.WorkbenchSortSetting, error) {
				return &settingv3.WorkbenchSortSetting{}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getUserWorkbenchOrders",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device, _ *settingv3.WorkbenchSortSetting, _ bool) ([]*workbench_mod.WorkbenchItem, map[int64]bool, map[int64]string, error) {
				return []*workbench_mod.WorkbenchItem{
						{ID: 1101, Name: "企业工作台", IsHidden: workbench_mod.WorkbenchVisibleHidden},
						{ID: 2201, Name: "成员工作台A", IsHidden: workbench_mod.WorkbenchVisibleShow},
						{ID: 2202, Name: "成员工作台B", IsHidden: workbench_mod.WorkbenchVisibleShow},
					},
					map[int64]bool{},
					map[int64]string{
						1101: workbench_mod.WorkbenchDimensionCompany,
						2201: workbench_mod.WorkbenchDimensionUser,
						2202: workbench_mod.WorkbenchDimensionUser,
					},
					nil
			})

		err := svc.ensureAtLeastOneWorkbenchVisibleAfterUserHide(context.Background(), 1, 2, &pkg.Device{Platform: "pc"}, map[int64]bool{
			2201: true,
			2202: true,
		})
		So(err, ShouldNotBeNil)
		So(err.Error(), ShouldContainSubstring, "至少保留一个可见工作台")
	})

	Convey("should reject when unfinished member remains but last initialized members are hidden", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			setting: &rpc.WorkspaceSettingRepoImpl{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "GetUserWorkspaceSwitch",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "batchUserWorkbenchInitializedSet",
			func(_ *Service, _ context.Context, ids []int64) (map[int64]struct{}, error) {
				out := make(map[int64]struct{}, len(ids))
				for _, id := range ids {
					if id == 2201 {
						out[id] = struct{}{}
					}
				}
				return out, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getDefaultWorkbenchIsHidden",
			func(_ *Service, _ context.Context, _, _ int64, _ *pkg.Device) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "queryWorkbenchSortSetting",
			func(_ *Service, _ context.Context, _ int64) (*settingv3.WorkbenchSortSetting, error) {
				return &settingv3.WorkbenchSortSetting{}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getUserWorkbenchOrders",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device, _ *settingv3.WorkbenchSortSetting, _ bool) ([]*workbench_mod.WorkbenchItem, map[int64]bool, map[int64]string, error) {
				return []*workbench_mod.WorkbenchItem{
						{ID: 1101, Name: "企业工作台", IsHidden: workbench_mod.WorkbenchVisibleHidden},
						{ID: 2201, Name: "正式成员台", IsHidden: workbench_mod.WorkbenchVisibleShow},
						{ID: 9001, Name: "半成品", IsHidden: workbench_mod.WorkbenchVisibleShow},
					},
					map[int64]bool{},
					map[int64]string{
						1101: workbench_mod.WorkbenchDimensionCompany,
						2201: workbench_mod.WorkbenchDimensionUser,
						9001: workbench_mod.WorkbenchDimensionUser,
					},
					nil
			})

		err := svc.ensureAtLeastOneWorkbenchVisibleAfterUserHide(context.Background(), 1, 2, &pkg.Device{Platform: "pc"}, map[int64]bool{
			2201: true,
		})
		So(err, ShouldNotBeNil)
		So(err.Error(), ShouldContainSubstring, "至少保留一个可见工作台")
	})
}

func TestService_ensureAtLeastOneWorkbenchVisibleAfterCompanyHide(t *testing.T) {
	Convey("should allow when request keeps one company workbench visible", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			setting: &rpc.WorkspaceSettingRepoImpl{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "GetUserWorkspaceSwitch",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return true, nil
			})

		err := svc.ensureAtLeastOneWorkbenchVisibleAfterCompanyHide(context.Background(), 1, 2, &pkg.Device{Platform: "pc"}, map[int64]bool{
			1101: true,
			1102: false,
		})
		So(err, ShouldBeNil)
	})

	Convey("should allow when default workbench still visible", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			setting: &rpc.WorkspaceSettingRepoImpl{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "GetUserWorkspaceSwitch",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getDefaultWorkbenchIsHidden",
			func(_ *Service, _ context.Context, _, _ int64, _ *pkg.Device) (bool, error) {
				return false, nil
			})

		err := svc.ensureAtLeastOneWorkbenchVisibleAfterCompanyHide(context.Background(), 1, 2, &pkg.Device{Platform: "pc"}, map[int64]bool{
			1101: true,
			1102: true,
		})
		So(err, ShouldBeNil)
	})

	Convey("should allow when initialized member workbench still visible after hiding all companies", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			setting: &rpc.WorkspaceSettingRepoImpl{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "GetUserWorkspaceSwitch",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getDefaultWorkbenchIsHidden",
			func(_ *Service, _ context.Context, _, _ int64, _ *pkg.Device) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "queryWorkbenchSortSetting",
			func(_ *Service, _ context.Context, _ int64) (*settingv3.WorkbenchSortSetting, error) {
				return &settingv3.WorkbenchSortSetting{}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getUserWorkbenchOrders",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device, _ *settingv3.WorkbenchSortSetting, _ bool) ([]*workbench_mod.WorkbenchItem, map[int64]bool, map[int64]string, error) {
				return []*workbench_mod.WorkbenchItem{
						{ID: 1101, Name: "企业工作台", IsHidden: workbench_mod.WorkbenchVisibleShow},
						{ID: 2201, Name: "成员工作台", IsHidden: workbench_mod.WorkbenchVisibleShow},
					},
					map[int64]bool{},
					map[int64]string{
						1101: workbench_mod.WorkbenchDimensionCompany,
						2201: workbench_mod.WorkbenchDimensionUser,
					},
					nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "batchUserWorkbenchInitializedSet",
			func(_ *Service, _ context.Context, ids []int64) (map[int64]struct{}, error) {
				out := make(map[int64]struct{}, len(ids))
				for _, id := range ids {
					if id == 2201 {
						out[id] = struct{}{}
					}
				}
				return out, nil
			})

		err := svc.ensureAtLeastOneWorkbenchVisibleAfterCompanyHide(context.Background(), 1, 2, &pkg.Device{Platform: "pc"}, map[int64]bool{
			1101: true,
		})
		So(err, ShouldBeNil)
	})

	Convey("should reject when default and members already hidden and request hides last companies", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			setting: &rpc.WorkspaceSettingRepoImpl{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "GetUserWorkspaceSwitch",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getDefaultWorkbenchIsHidden",
			func(_ *Service, _ context.Context, _, _ int64, _ *pkg.Device) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "queryWorkbenchSortSetting",
			func(_ *Service, _ context.Context, _ int64) (*settingv3.WorkbenchSortSetting, error) {
				return &settingv3.WorkbenchSortSetting{}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getUserWorkbenchOrders",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device, _ *settingv3.WorkbenchSortSetting, _ bool) ([]*workbench_mod.WorkbenchItem, map[int64]bool, map[int64]string, error) {
				return []*workbench_mod.WorkbenchItem{
						{ID: 1101, Name: "企业工作台A", IsHidden: workbench_mod.WorkbenchVisibleShow},
						{ID: 1102, Name: "企业工作台B", IsHidden: workbench_mod.WorkbenchVisibleShow},
						{ID: 2201, Name: "成员工作台", IsHidden: workbench_mod.WorkbenchVisibleHidden},
					},
					map[int64]bool{},
					map[int64]string{
						1101: workbench_mod.WorkbenchDimensionCompany,
						1102: workbench_mod.WorkbenchDimensionCompany,
						2201: workbench_mod.WorkbenchDimensionUser,
					},
					nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "batchUserWorkbenchInitializedSet",
			func(_ *Service, _ context.Context, ids []int64) (map[int64]struct{}, error) {
				out := make(map[int64]struct{}, len(ids))
				for _, id := range ids {
					if id == 2201 {
						out[id] = struct{}{}
					}
				}
				return out, nil
			})

		err := svc.ensureAtLeastOneWorkbenchVisibleAfterCompanyHide(context.Background(), 1, 2, &pkg.Device{Platform: "pc"}, map[int64]bool{
			1101: true,
			1102: true,
		})
		So(err, ShouldNotBeNil)
		So(err.Error(), ShouldContainSubstring, "至少保留一个可见工作台")
	})

	Convey("should reject when only unfinished member remains after hiding all companies", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			setting: &rpc.WorkspaceSettingRepoImpl{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&rpc.WorkspaceSettingRepoImpl{}), "GetUserWorkspaceSwitch",
			func(_ *rpc.WorkspaceSettingRepoImpl, _ context.Context, _ int64) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getDefaultWorkbenchIsHidden",
			func(_ *Service, _ context.Context, _, _ int64, _ *pkg.Device) (bool, error) {
				return true, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "queryWorkbenchSortSetting",
			func(_ *Service, _ context.Context, _ int64) (*settingv3.WorkbenchSortSetting, error) {
				return &settingv3.WorkbenchSortSetting{}, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "getUserWorkbenchOrders",
			func(_ *Service, _ context.Context, _ int64, _ int64, _ *pkg.Device, _ *settingv3.WorkbenchSortSetting, _ bool) ([]*workbench_mod.WorkbenchItem, map[int64]bool, map[int64]string, error) {
				return []*workbench_mod.WorkbenchItem{
						{ID: 1101, Name: "企业工作台", IsHidden: workbench_mod.WorkbenchVisibleShow},
						{ID: 9001, Name: "半成品", IsHidden: workbench_mod.WorkbenchVisibleShow},
					},
					map[int64]bool{},
					map[int64]string{
						1101: workbench_mod.WorkbenchDimensionCompany,
						9001: workbench_mod.WorkbenchDimensionUser,
					},
					nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "batchUserWorkbenchInitializedSet",
			func(_ *Service, _ context.Context, ids []int64) (map[int64]struct{}, error) {
				return map[int64]struct{}{}, nil
			})

		err := svc.ensureAtLeastOneWorkbenchVisibleAfterCompanyHide(context.Background(), 1, 2, &pkg.Device{Platform: "pc"}, map[int64]bool{
			1101: true,
		})
		So(err, ShouldNotBeNil)
		So(err.Error(), ShouldContainSubstring, "至少保留一个可见工作台")
	})
}

func TestService_handleSortAndVisibleUpdate_RejectHideLastCompany(t *testing.T) {
	Convey("should reject before write when company hide would leave no visible workbench", t, func() {
		customStub.CustomPatchReset()
		defer customStub.CustomPatchReset()

		svc := &Service{
			workbenchDao: &cwdao.CustomWorkbenchDaoDaoImpl{},
		}
		customStub.patches.ApplyMethod(reflect.TypeOf(&cwdao.CustomWorkbenchDaoDaoImpl{}), "GetCustomWorkbenchByIDs",
			func(_ *cwdao.CustomWorkbenchDaoDaoImpl, _ context.Context, ids []int64) ([]*workbench_mod.DaoWorkbench, error) {
				res := make([]*workbench_mod.DaoWorkbench, 0, len(ids))
				for _, id := range ids {
					res = append(res, &workbench_mod.DaoWorkbench{
						WorkbenchId:        id,
						CompId:             1,
						Status:             workbench_mod.WorkbenchStatusActive,
						WorkbenchDimension: workbench_mod.WorkbenchDimensionCompany,
						DisplayClient:      int64(workbench_mod.DisplayClientTypeAll),
					})
				}
				return res, nil
			})
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "ensureAtLeastOneWorkbenchVisibleAfterCompanyHide",
			func(_ *Service, _ context.Context, _, _ int64, _ *pkg.Device, _ map[int64]bool) error {
				return errors.New("至少保留一个可见工作台")
			})
		replaceCalled := false
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "replaceWorkbenchOrdersByIDs",
			func(_ *Service, _ context.Context, _, _ int64, _ []int64, _ []*workbench_mod.DaoWorkbenchOrder) error {
				replaceCalled = true
				return nil
			})
		applyCalled := false
		customStub.patches.ApplyMethod(reflect.TypeOf(&Service{}), "applyWorkbenchHiddenStates",
			func(_ *Service, _ context.Context, _, _ int64, _ map[int64]bool) error {
				applyCalled = true
				return nil
			})

		err := svc.handleSortAndVisibleUpdate(context.Background(), 1, 2, &workbench_mod.RequestUpdateWorkbenchsOrderV2{
			Orders: []workbench_mod.WorkbenchsOrder{
				{Id: 1101, IsHidden: true},
			},
		}, workbench_mod.WorkbenchClientTypePC, true, &pkg.Device{Platform: "pc"})
		So(err, ShouldNotBeNil)
		So(err.Error(), ShouldContainSubstring, "至少保留一个可见工作台")
		So(replaceCalled, ShouldBeFalse)
		So(applyCalled, ShouldBeFalse)
	})
}

func errorResult(err error) string {
	if err == nil {
		return ""
	}
	e, ok := err.(*libErr.Error)
	if !ok {
		return ""
	}
	return e.Result
}
