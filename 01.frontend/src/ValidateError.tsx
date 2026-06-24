export const ValidateError = (props: { errors: {[name: string]: Array<string>} | null, target: string}) => {

    return (
        <>
        {
            props.errors &&
            props.errors[props.target] && 
           <div className="error">{props.errors[props.target].map(msg => (<div>{msg}</div>))}</div>
        }
        </>
    )
};