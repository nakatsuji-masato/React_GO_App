import { useState } from "react";
import "../../css/login.css";
import { API } from "../../models/API";
import { Method, ValidateErrorData } from "../../models/Enum";
import { ValidateError } from "../../ValidateError";
import { Auth } from "../../models/Auth";
import { Navi } from "../../lib/Navi";
import { RouteList } from "../../config/RouteList";
import { AlertMessage } from "../../lib/AlertMessage";

export const Login = () => {

    const [ errors, setErrors ] = useState<ValidateErrorData>({});
    const [ username, setUsername ] = useState<string>("");
    const [ password, setPassword ] = useState<string>("");

    // ログイン認証済チェック
    if (Auth.loginCheck()) {
        // ログイン済みの場合
        return <p>すでにログインいるため、この画面は表示できません。</p>;
    }

    const submit = async () => {

        setErrors({});
        const res = await Auth.login(username, password);

        if (!res.status){
            if (res.validateErrors) {
                setErrors(res.validateErrors);
                return;
            }

            AlertMessage.open({
                message: "入力いただいたIDPWでは現在ログインができません。",
                timeout: 5000,
            })

            return;
        }

        Navi.next(RouteList.Logined.Logined);
    };

    return (
        <div className="login">
            <h2>Login</h2>
            <div className="item">
                <input
                value={username}
                onChange={(e)=>{ setUsername(e.target.value) }}/>
                <ValidateError errors={errors} target="username" />
            </div>
            <div className="item">
                <input
                type="password"
                value={password}
                onChange={(e)=>{ setPassword(e.target.value) }}/>
                <ValidateError errors={errors} target="password" />
            </div>
            <button onClick={submit}>Login</button>
        </div>
    )
};