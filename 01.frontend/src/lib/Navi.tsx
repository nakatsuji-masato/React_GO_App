import { NavigateFunction, NavigateOptions, useNavigate, useParams, useSearchParams } from "react-router-dom";
import { RouteBase } from "./App";

let navigate : NavigateFunction;

export class Navi {

    public static get(path: string | RouteBase, args?: {[name: string] : string | number | null}) {
        let path_;
        if (path instanceof RouteBase){
            path_ = path.path;
        }
        else {
            path_ = path;
        }
        if (args) {
            const c = Object.keys(args)
            for(let n = 0 ; n < c.length ; n++) {
                const key = c[n];
                const value = args[key];
                if (value === null) {
                    path_ = path_.split(":" + key).join("");
                }
                else {
                    path_ = path_.split(":" + key).join(value.toString());                
                }
            }            
        }
        return path_;
    }

    public static next(nextPath: RouteBase, args?: {[name: string] : string | number | null }, options?: NavigateOptions) {
        return this.go(nextPath.path, args, options);
    }

    public static go(path: string, args?: {[name: string] : string | number | null }, options?: NavigateOptions) {
        let path_ = path;
        if (args) {
            const c = Object.keys(args)
            for(let n = 0 ; n < c.length ; n++) {
                const key = c[n];
                const value = args[key];
                if (value === null) {
                    path_ = path_.split(":" + key).join("");
                }
                else {
                    path_ = path_.split(":" + key).join(value.toString());                
                }
            }            
        }
        navigate(path_, options);
    }

    public static back() {
        navigate(-1);
    }

    public static query() {
        return (()=>{
            return useParams();
        })();
    }

    public static searchParam() {
        return (()=>{
            const [ searchParams ] = useSearchParams();
            return searchParams;
        })();

    }
}

export const NaviComponent = () => {
    navigate = useNavigate();
    return (<></>);
}