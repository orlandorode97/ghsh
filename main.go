package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path"
	"strings"
	"syscall"
)

func main() {
	// scanner lee de r, en este lo que escribamos por la terminal
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("\n$gosh > ")
		if !scanner.Scan() {
			break
		}

		if scanner.Err() != nil {
			fmt.Fprintln(os.Stderr, scanner.Err())
			break
		}

		// extraemos el input de la shell, quitando espacios extras.
		command := strings.TrimSpace(scanner.Text())
		if command == "" {
			continue
		}

		if command == "exit" {
			break
		}

		args := strings.Fields(command)
		if args[0] == "cd" {
			current, err := os.Getwd()
			if err != nil {
				fmt.Fprintf(os.Stderr, err.Error())
				continue
			}
			newPwd := path.Join(current, args[1])
			if err = os.Chdir(newPwd); err != nil {
				fmt.Fprintf(os.Stderr, err.Error())
			}
			continue
		}

		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()

		cmds := pipe(ctx, command)
		if len(cmds) > 1 {
			output, err := executePipeCommands(ctx, cmds)
			fmt.Println(output, err)
			if err != nil {
				fmt.Fprint(os.Stderr, err.Error())
				continue
			}
			fmt.Fprint(os.Stdout, string(output))
			continue
		}

		cmds[0].Stdout = os.Stdout
		if err := cmds[0].Run(); err != nil {
			if errors.Is(ctx.Err(), context.Canceled) {
				fmt.Fprint(os.Stderr, err)
				continue
			}
			fmt.Fprintln(os.Stderr, err)
		}
	}
}

func executePipeCommands(ctx context.Context, cmds []*exec.Cmd) ([]byte, error) {
	// La salida un programa es la entrada de otro
	var stdErr bytes.Buffer
	for i := 0; i < len(cmds); i++ {
		if i < len(cmds)-1 {
			cmds[i].Stderr = &stdErr
			pipeOut, err := cmds[i].StdoutPipe()
			if err != nil {
				return nil, err
			}
			cmds[i+1].Stdin = pipeOut
		}
	}

	// el ultimo cmd va a contener la cadena del output
	var outBuf bytes.Buffer
	cmds[len(cmds)-1].Stdout = &outBuf
	for _, cmd := range cmds {
		if err := cmd.Start(); err != nil {
			if errors.Is(ctx.Err(), context.Canceled) {
				return nil, err
			}

			return nil, err
		}
	}

	for _, cmd := range cmds {
		if err := cmd.Wait(); err != nil {
			return nil, err
		}
	}

	return outBuf.Bytes(), nil
}

func pipe(ctx context.Context, cmd string) []*exec.Cmd {
	cmdPipes := strings.Split(cmd, "|")
	lenCmds := 1
	if len(cmdPipes) != 0 {
		lenCmds = len(cmdPipes)
	}
	cmds := make([]*exec.Cmd, lenCmds)
	for i, cmd := range cmdPipes {
		// Separamos por espacios
		args := strings.Fields(cmd)
		// args[0] es el nombre del comando a ejectuar
		// arg[1:]... son los argumentos de args[0]
		newCmd := exec.CommandContext(ctx, args[0], args[1:]...)
		// Conectamos un proceso hijo I/O
		cmds[i] = newCmd
	}
	return cmds
}
