import { AlertMessage, ShortMessage } from "../../lib";
import { Layout } from "../Layout";
import { Auth } from "../../models/Auth";
import { AuthenticatedAPI } from "../../models/API";
import { UnAuthoricated } from "../Error/UnAuthoricated";

export const Logined = () => {
    
    // ログイン認証済チェック
    if (!Auth.loginCheck()) return UnAuthoricated();

    const onClick = async () => {

        const res = await AuthenticatedAPI("/logined");

        if (!res.status){
            AlertMessage.open({
                message: "テスト用認証APIの接続に失敗しました。",
                timeout: 5000,
            });
            return;
        }

        ShortMessage.open({
            message: "認証付APIへの接続が成功しました",
            timeout: 5000,
        });
    };
    
    return (
        <Layout>
            <h2>Logined Hallo!</h2>
            <p><button className="button" onClick={onClick}>認証付API接続チェック</button></p>
        </Layout>
    );
};