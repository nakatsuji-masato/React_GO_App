import { useEffect, useState } from "react";
import { Layout } from "../Layout";
import { API } from "../../models/API";
import { Method, ValidateErrorData } from "../../models/Enum";
import { ValidateError } from "../../ValidateError";
import { Navi } from "../../lib/Navi";
import { AlertMessage } from "../../lib/AlertMessage";
import { RouteList } from "../../config/RouteList";
import { ShortMessage } from "../../lib/ShortMessage";

export const Page2Edit = () => {

    const id = Navi.query().id;

    const [ name, setName ] = useState<string>();
    const [ code, setCode ] = useState<string>();
    const [ description, setDescription ] = useState<string>();
    const [ errors, setErrors ] =useState<ValidateErrorData>({});

    // 画面読込時イベント
    const load = async () => {
    
        if (!id) return;

        const res = await API("/page2/detail", {
            query: { id },
        });

        if (!res.status) {
            AlertMessage.open({
                message: "Page2の情報を取得できませんでした",
                timeout: 5000,  
            });
        }
        
        setName(res.data.name);
        setCode(res.data.code);
        setDescription(res.data.description);
    };

    // Saveボタン押下時イベント
    const submit = async () => {

        const body = {
            id,
            name,
            code,
            description,
        };

        const res = await API("/page2/edit", {
            method: Method.POST,
            body,
        });

        if (!res.status){
            if (res.validateErrors) {
                setErrors(res.validateErrors);
                return;
            }
        }

        ShortMessage.open({
            message: "Page2の情報を保存しました",
            timeout: 5000,
        });

        Navi.next(RouteList.Page2.List);
    };

    useEffect(()=>{
        load();
    }, [id]);

    return (
        <Layout>
            <h2>Add/Edit Page2</h2>
            <table className="form">
                <tr>
                    <th>Name</th>
                    <td>
                        <input 
                        type="text" 
                        value={name}
                        onChange={(e)=>{ setName(e.target.value) }} 
                        />
                        <ValidateError errors={errors} target="name" />
                    </td>
                </tr>
                <tr>
                    <th>Code</th>
                    <td>
                        <input 
                        type="text" 
                        value={code}
                        onChange={(e)=>{ setCode(e.target.value) }} 
                        />
                        <ValidateError errors={errors} target="code" />
                    </td>
                </tr>
                <tr>
                    <th>Description</th>
                    <td>
                        <textarea 
                        style={{ height: 100, width:300 }}
                        value={description}
                        onChange={(e)=>{ setDescription(e.target.value) }} 
                        />
                        <ValidateError errors={errors} target="description" />
                    </td>
                </tr>
                <tr>
                    <th></th>
                    <td>
                        <button className="button" onClick={submit}>Save</button>
                    </td>
                </tr>
            </table>
        </Layout>
    )
};