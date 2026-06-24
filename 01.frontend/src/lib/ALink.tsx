import { Link } from "react-router-dom";
import { RouteBase } from "./App";
import { Navi } from "./Navi";
import { JSX } from "react";

export const ALink = (props: { 
    children: string | JSX.Element, 
    to: RouteBase, 
    params?: {[name: string]: string | number | null}, 
    id?: string, 
    className?: string,
})=>{

    return (
        <Link 
        to={Navi.get(props.to, props.params)} 
        id={props.id} 
        className={props.className}
        >{props.children}</Link>
    );
};