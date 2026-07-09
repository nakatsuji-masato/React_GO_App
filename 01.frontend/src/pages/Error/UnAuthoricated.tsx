import { RouteList } from "../../config/RouteList";
import { ALink } from "../../lib";
import { Layout } from "../Layout";

export const UnAuthoricated = () => {

    return (
        <Layout>
            <div>
                <h2>Authentication denied</h2>
                <div>User login is required to open this screen.</div>
                <div><ALink to={RouteList.Home}>TOP Page</ALink></div>
            </div>
        </Layout>
    )
};