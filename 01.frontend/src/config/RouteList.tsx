import { Rtn } from "../lib";
import { Home } from "../pages/Home";
import { Login } from "../pages/Users/Login";
import { Logined } from "../pages/Users/Logined";
import { Page2Detail } from "../pages/Page2/Detail";
import { Page2Edit } from "../pages/Page2/Edit";
import { Page2List } from "../pages/Page2/List";
import { UserCreate } from "../pages/Users/Create";

/** 画面ルートリスト */
export const RouteList = {

    /** TOPページ */
    Home: Rtn("/", Home),

    /** ログイン */
    Login: {

        /** ログイン画面 */
        Login: Rtn("/login", Login),

        /** パスワードがない場合の画面 */
        NoExistPW: Rtn("/login/noexistspw", Login),
    },

    Logined: {
        Logined: Rtn("/logined", Logined),
    },

    UserCreate: Rtn("/userCreate", UserCreate),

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