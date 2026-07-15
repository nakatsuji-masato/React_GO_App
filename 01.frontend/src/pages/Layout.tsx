import { Navi, ALink } from "../lib";
import { RouteList } from "../config/RouteList";
import { Auth } from "../models/Auth";

export const Layout = (props: { children: React.ReactNode }) => {

    const logout = async () => {
        await Auth.logout();
        Navi.next(RouteList.Home);
    };

    return (
        <div>
            <header>
                <h1>React+Go App</h1>
                {Auth.loginCheck() ?
                    <>
                        <span className="logout" onClick={logout}>Logout</span>
                        <span>Login: {Auth.get().user}</span>
                    </>
                    :
                    <ALink to={RouteList.Login.Login}>Login</ALink>                    
                }
            </header>
            <div className="mcontent">
                {props.children}
            </div>
        </div>
    );

};