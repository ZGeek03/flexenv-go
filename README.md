# flexenv-go

Go library for pulling in environment values from multiple sources dynamically. The idea for this is loosely inspired by the Pydantic library for Python. Although Go does not need the same type validation that Pydantic supplies, the abstracted environment parsing is valuable and not something that a one-off library supports that I have found.

## Basic Usage

By using struct tags, you can determine how a particular field will be resolved. The options for resolution are CLI Arguments, Environment Variables, and a static Default Value. The following chart contains all of the options that can be attached to a particular field.

Note that any boolean flags that are defined here can also be defined globally during the instantiation of FlexEnv. Global flag definitions will supercede local usage.

| Option       | Required? | Type    | Description                                                                                                | Example                                      |
| ------------ | --------- | ------- | ---------------------------------------------------------------------------------------------------------- | -------------------------------------------- |
| name         | Yes       | string  | The name of the variable as it is found in the environment                                                 | `flex:"name=email,desc=A user email"`        |
| desc         | Yes       | string  | A short description of the variable being resolved.                                                        | `flex:"name=email,desc=A user email"`        |
| default      | No        | string  | The default value if no value is found in the environment. Without it, a value is considered required.     | `flex:"name=id,default=some default"`        |
| parseCliArgs | No        | boolean | Determines whether the CLI Arguments are to be used to resolve the value                                   | `flex:"name=id,desc=something,parseCliArgs"` |
| cliSnakeCase | No        | boolean | If snake case is desired for CLI argument searches. If false, underscores will be removed for CLI lookups. | `flex:"name=id,desc=something,cliSnakeCase"` |

Resolution presedence is CLI Args -> Environment Variables -> Default Value.

### Example

```golang
type User struct {
    // required ID, parsed from cli args and environment.
    ID    int    `flex:"name=id,desc=n/a,parseCliArgs"`
    // required email, with a multi-word description. Only comes from environment variables.
	Email string `flex:"name=email,desc=Users Email"`
    // non-required role, with a default "standard". Comes from cli args and environment variables.
	Role  string `flex:"name=role,desc=User Role,default=standard,parseCliArgs"`
}
```

## Current Limitations

* Cannot parse any other data type except for strings
* Returns upon first missing required value, instead of listing all missing fields
* Empty tag values are unverified behavior
* Tests do not exist to validate proper behavior