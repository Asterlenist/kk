package cmd

func PkgInstall(args []string) error {
	if err := validateNames(args, "usage: kk -i <package> [package...]"); err != nil {
		return err
	}
	manager, err := detectManager()
	if err != nil {
		return err
	}
	program, commandArgs, err := packageCommand(manager, "install", args)
	if err != nil {
		return err
	}
	return runCommand(program, commandArgs...)
}
