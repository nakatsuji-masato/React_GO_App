import { Layout } from "../Layout";
import { RouteList } from "../../config/RouteList";
import { useEffect, useState } from "react";
import { API } from "../../models/API";
import { AlertMessage } from "../../lib/AlertMessage";
import { ALink } from "../../lib/ALink";
import { Confirm } from "../../lib/Confirm";

export interface Page2Data {
    id: string,
    name: string,
    description: string,
    code: string,
    createDate: string,
    updateDate: string,
}

export const Page2List = () => {

    const [ list, setList ] = useState<Array<Page2Data>>([]);

    const load = async () => {
        const res = await API("/page2/list");

        if (!res.status) {
            AlertMessage.open({
                message: "Page2のリスト取得に失敗しました",
                timeout: 5000,
            });
            return;
        }

        setList(res.list);
    };

    const onDelete = async (deleteId: string) => {

        if (!await Confirm(<><p>Page2の情報を削除します。<br/>よろしいですか？</p></>)) return;

        console.log("delete ... OK");
    };

    useEffect(()=>{
        load();
    }, []);

    return (
        <Layout>
            <h2>Page2 List</h2>

            <div>
                <ALink to={RouteList.Page2.Edit}>+ Add Item</ALink>
            </div>

            {list ?
            <div className="tablelist">
                <table className="list">
                    <thead>
                        <th></th>
                        <th style={{ width: 150 }}>Create Date</th>
                        <th>Name</th>
                        <th style={{ width: 100 }}>Code</th>
                        <th style={{ width: 150 }}></th>
                    </thead>
                    <tbody>
                        {list.map(l_ => {
                            return <tr>
                                <td></td>
                                <td>{l_.createDate}</td>
                                <td>
                                    <ALink 
                                    to={RouteList.Page2.Detail} 
                                    params={{ id: l_.id }}>
                                        {l_.name}
                                    </ALink>
                                </td>
                                <td>{l_.code}</td>
                                <td>
                                    <ALink 
                                    to={RouteList.Page2.Edit} 
                                    params={{ id: l_.id }} 
                                    className="button small edit">Edit</ALink>
                                    <button 
                                    onClick={()=>{ onDelete(l_.id) }} 
                                    className="button small delete">Delete</button>
                                </td>
                            </tr>;
                        })}
                    </tbody>
                </table>
            </div>
            : ""}
        </Layout>
    );
};