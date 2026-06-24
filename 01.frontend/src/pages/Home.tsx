import { Layout } from "./Layout"
import { RouteList } from "../config/RouteList";
import { ALink } from "../lib/ALink";

export const Home = () => {

    return (
        <Layout>
            <div style={{ textAlign: "center" }}>
                <h1>Welcome To Home!</h1>
                <div><ALink to={RouteList.Page1} className="button">Go to Page1</ALink></div>
                <div><ALink to={RouteList.Page2.List} className="button">Go to Page2/List</ALink></div>
            </div>
        </Layout>
    );
};