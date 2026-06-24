export const Layout = (props: { children: React.ReactNode }) => {

    return (
        <div>
            <header>
                <h1>React+Go App</h1>
            </header>
            <div className="mcontent">
                {props.children}
            </div>
        </div>
    );

};