import { useEffect, useState } from "react";
import { Navi } from "../../lib/Navi";
import { Layout } from "../Layout";
import { API } from "../../models/API";
import { AlertMessage } from "../../lib/AlertMessage";
import { Page2Data } from "./List";
import { Method } from "../../models/Enum";

export const Page2Detail = () => {

    const id = Navi.query().id;

    console.log(id);

    const [data, setData] = useState<Page2Data>();

    const load = async () => {
        const res = await API("/page2/detail", {
            method: Method.GET,
            query: { id },
        })

        if (!res.status) {

            AlertMessage.open({
                message: "Page2情報取得に失敗しました",
                timeout: 5000,
            });
            return;
        }

        setData(res.data);
    };

    useEffect(() => {
        load();
    }, [id]);

    return (
        <Layout>
            <h2>Page2 Detail</h2>

            {data ?
                <table className="form">
                    <tr>
                        <th>Create Date</th>
                        <td>
                            {data.createDate}
                        </td>
                        <th>Update Date</th>
                        <td>
                            {data.updateDate}
                        </td>
                    </tr>
                    <tr>
                        <th>Name</th>
                        <td colSpan={3}>
                            {data.name}
                        </td>
                    </tr>
                    <tr>
                        <th>Code</th>
                        <td colSpan={3}>
                            {data.code}
                        </td>
                    </tr>
                    <tr>
                        <th>Description</th>
                        <td colSpan={3}>
                            {data.description}
                        </td>
                    </tr>
                </table>
                : ""}
        </Layout>
    )
};