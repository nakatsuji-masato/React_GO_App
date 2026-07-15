import { useState } from "react";
import { Layout } from "../Layout";
import { API } from "../../models/API";
import { Method, ValidateErrorData } from "../../models/Enum";
import { AlertMessage, Navi, ShortMessage } from "../../lib";
import { RouteList } from "../../config/RouteList";
import { ValidateError } from "../../ValidateError";

export const UserCreate = () => {

    const [ user, setUser ] = useState<string>();
    const [ email, setEmail ] = useState<string>();
    const [ password, setPassword ] = useState<string>();
    const [ password2, setPassword2 ] = useState<string>();
    const [ errors, setErrors ] = useState<ValidateErrorData>({});

    const submit = async () => {

        const body = {
            user,
            email,
            password,
            password2,
        };

        const res = await API("/user/create", {
            method: Method.POST,
            body,
        });

        if (!res.status){
            if (res.validateErrors) {
                setErrors(res.validateErrors);
            }
            else {
                AlertMessage.open({
                    message: "ユーザー登録に失敗しました",
                    timeout: 5000,
                });
            }
            return;
        }

        ShortMessage.open({
            message: "ユーザー登録が完了しました",
            timeout: 5000,
        });

        Navi.next(RouteList.Login.Login);
    };

    return (
        <Layout>
            <h2>User Create</h2>
            <table className="form">
                <tr>
                    <th>User Name</th>
                    <td>
                        <input
                        type="text"
                        defaultValue={user}
                        onChange={(e)=>{ setUser(e.target.value) }}
                        />
                        <ValidateError errors={errors} target="user" />
                    </td>
                </tr>
                <tr>
                    <th>Email</th>
                    <td>
                        <input
                        type="text"
                        defaultValue={email}
                        onChange={(e)=>{ setEmail(e.target.value) }}
                        />
                        <ValidateError errors={errors} target="email" />
                    </td>
                </tr>
                <tr>
                    <th>Password</th>
                    <td>
                        <input
                        type="password"
                        defaultValue={password}
                        onChange={(e)=>{ setPassword(e.target.value) }}
                        />
                        <br />
                        <br />
                        <input
                        type="password"
                        defaultValue={password2}
                        onChange={(e)=>{ setPassword2(e.target.value) }}
                        />
                        <ValidateError errors={errors} target="password" />
                    </td>
                </tr>
                <tr>
                    <th></th>
                    <td>
                        <button className="button" onClick={submit}>Create</button>
                    </td>
                </tr>
            </table>
        </Layout>
    );

};