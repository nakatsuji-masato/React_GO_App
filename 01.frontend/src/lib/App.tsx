import { JSX } from "react";

export interface IRoutings {
    [name: string] : RouteBase | IRoutings,
}

export enum RouteType {
    Hash,
    Browser,
}

export interface IApp {

    routeType: RouteType,

    routings: IRoutings,

    notFoundPage?: () => JSX.Element,

    backgrounds?: Array< () => void >,

    binds?: Array<() => JSX.Element>,
}

export let AppConfig : IApp;

export const App = (appConfig: IApp) => {
    AppConfig = appConfig;
};

export class RouteBase {

    public _path : string | undefined;

    public _element : (()=>JSX.Element) | undefined;

    public constructor(path: string, element: ()=>JSX.Element) {
        this._path = path;
        this._element = element;
    }

    public get path() : string {
        return this._path!;
    }

    public get element() : ()=>JSX.Element {
        return this._element!;
    }
}

export const Rtn = (path: string, element: ()=>JSX.Element) => {
    return new RouteBase(path, element);
};