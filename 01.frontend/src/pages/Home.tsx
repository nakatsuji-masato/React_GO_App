import { Layout } from "./Layout"
import { RouteList } from "../config/RouteList";
import { ALink } from "../lib/ALink";

/**
 * TOP画面
 * @returns 
 */
export const Home = () => {

    return (
        <Layout>
            <div style={{ textAlign: "center" }}>
                <h1>Welcome To Home!</h1>
                <div style={{ marginBottom: 10 }}><ALink to={RouteList.Page2.List} className="button">Go to Page2</ALink></div>
            </div>
        </Layout>
    );
};