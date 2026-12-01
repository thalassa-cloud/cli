package machines

import (
	"fmt"
	"io"
	"os"
	"os/signal"
	"sync"

	"github.com/gorilla/websocket"
	"github.com/spf13/cobra"

	"github.com/thalassa-cloud/cli/internal/completion"
	"github.com/thalassa-cloud/cli/internal/thalassaclient"
)

var consoleCmd = &cobra.Command{
	Use:               "console",
	Short:             "Open a machine console",
	Long:              "Open a raw websocket console session to a machine. This pipes stdin and stdout without local terminal emulation.",
	Example:           "tcloud compute machines console vm-123",
	Aliases:           []string{"serial", "tty"},
	Args:              cobra.MaximumNArgs(1),
	ValidArgsFunction: completion.CompleteMachineID,
	RunE: func(cmd *cobra.Command, args []string) error {
		thalassaClient, err := thalassaclient.GetThalassaClient()
		if err != nil {
			return fmt.Errorf("failed to create client: %w", err)
		}

		machineIdentity, err := getSelectedMachine(args)
		if err != nil {
			return err
		}

		conn, err := thalassaClient.IaaS().MachineConsole(cmd.Context(), machineIdentity)
		if err != nil {
			return fmt.Errorf("failed to open machine console: %w", err)
		}

		fmt.Fprintf(os.Stderr, "Connected to machine console %s. Press Ctrl+C to disconnect.\n", machineIdentity)

		ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt)
		defer stop()

		errCh := make(chan error, 2)
		var once sync.Once
		closeConn := func() {
			once.Do(func() {
				_ = conn.Close()
			})
		}

		go func() {
			errCh <- pipeWebsocketToWriter(conn, os.Stdout)
			closeConn()
		}()
		go func() {
			errCh <- pipeReaderToWebsocket(conn, os.Stdin)
			closeConn()
		}()

		select {
		case <-ctx.Done():
			closeConn()
			fmt.Fprintln(os.Stderr, "Disconnected")
			return nil
		case err := <-errCh:
			closeConn()
			if err == nil || err == io.EOF || websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway) {
				fmt.Fprintln(os.Stderr, "Disconnected")
				return nil
			}
			return fmt.Errorf("console session ended: %w", err)
		}
	},
}

func pipeWebsocketToWriter(conn *websocket.Conn, w io.Writer) error {
	for {
		_, data, err := conn.ReadMessage()
		if err != nil {
			return err
		}
		if len(data) == 0 {
			continue
		}
		if _, err := w.Write(data); err != nil {
			return err
		}
	}
}

func pipeReaderToWebsocket(conn *websocket.Conn, r io.Reader) error {
	buf := make([]byte, 4096)
	for {
		n, err := r.Read(buf)
		if n > 0 {
			if writeErr := conn.WriteMessage(websocket.BinaryMessage, buf[:n]); writeErr != nil {
				return writeErr
			}
		}
		if err != nil {
			return err
		}
	}
}

func init() {
	MachinesCmd.AddCommand(consoleCmd)
}
