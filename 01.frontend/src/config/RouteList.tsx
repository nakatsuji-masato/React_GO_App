import { Rtn } from "../lib/App";
import { Home } from "../pages/Home";
import { Page1 } from "../pages/Page1";
import { Page2Detail } from "../pages/Page2/Detail";
import { Page2Edit } from "../pages/Page2/Edit";
import { Page2List } from "../pages/Page2/List";

/** 画面ルートリスト */
export const RouteList = {

    /** TOPページ */
    Home: Rtn("/", Home),

    /** Page1 */
    Page1: Rtn("/page1", Page1),

    /** Page2 */
    Page2: {

        /** Page2一覧画面 */
        List: Rtn("/page2", Page2List),

        /** Page2新規登録画面 */
        Add: Rtn("/page2/add", Page2Edit),

        /** Page2訂正画面 */
        Edit: Rtn("/page2/edit/:id", Page2Edit),

        /** Page2詳細画面 */
        Detail: Rtn("/page2/:id", Page2Detail),
    },
};