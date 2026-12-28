package commands

import (
	"fmt"
	"net/url"
	"time"

	"github.com/spf13/cobra"
)

var timerCmd = &cobra.Command{
	Use:   "timer",
	Short: "Track running timers",
	Long:  "Start, stop, and inspect Ponto timers. At most one runs per client; different clients can run in parallel.",
}

var timerStartCmd = &cobra.Command{
	Use:   "start",
	Short: "Start a timer",
	Long: `Start a timer. The server allows one running timer per client.

Omit --project to let the server apply your active default project.
Use --project 0 or --no-project to explicitly start without a project.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := domainClient()
		if err != nil {
			return err
		}
		if noProject, _ := cmd.Flags().GetBool("no-project"); noProject && changed(cmd, "project") {
			return fmt.Errorf("--project and --no-project cannot be used together")
		}
		timer := map[string]any{}
		if noProject, _ := cmd.Flags().GetBool("no-project"); noProject {
			timer["project_id"] = nil
		} else if projectID, ok, err := optionalInt(cmd, "project"); err != nil {
			return err
		} else if ok {
			timer["project_id"] = projectID
		}
		if taskID, ok, err := optionalInt(cmd, "task"); err != nil {
			return err
		} else if ok {
			timer["task_id"] = taskID
		}
		addStringIfChanged(cmd, timer, "description", "description")
		resp, err := c.Post("/timer", map[string]any{"timer": timer})
		if err != nil {
			return handleTimerConflict(err)
		}
		printMutation(resp.Data, "Timer started", []Breadcrumb{
			breadcrumb("status", "ponto timer status", "Show the running timer"),
			breadcrumb("stop", "ponto timer stop", "Stop the timer"),
		})
		return nil
	},
}

var timerStopCmd = &cobra.Command{
	Use:   "stop [ID]",
	Short: "Stop a running timer",
	Long: `Stop a running timer.

ID is optional while a single timer is running and required when there are several
(see 'ponto timer list').`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := domainClient()
		if err != nil {
			return err
		}
		path := "/timer"
		if len(args) == 1 {
			path += "?id=" + url.QueryEscape(args[0])
		}
		resp, err := c.Delete(path)
		if err != nil {
			return handleStopError(err)
		}
		if resp.StatusCode == 204 {
			printMutation(nil, "Timer discarded (duration 0:00:00)", []Breadcrumb{
				breadcrumb("start", "ponto timer start", "Start another timer"),
			})
			return nil
		}
		printMutation(resp.Data, "Timer stopped", []Breadcrumb{
			breadcrumb("list", "ponto entry list", "List time entries"),
			breadcrumb("start", "ponto timer start", "Start another timer"),
		})
		return nil
	},
}

var timerStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show the most recently started running timer",
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := domainClient()
		if err != nil {
			return err
		}
		resp, err := c.Get("/timer")
		if err != nil {
			return err
		}
		if resp.Data == nil {
			printDetail(nil, "No timer running", []Breadcrumb{
				breadcrumb("start", "ponto timer start", "Start a timer"),
			})
			return nil
		}
		data := enrichPresentation(resp.Data)
		if m, ok := data.(map[string]any); ok {
			if started, _ := m["started_at"].(string); started != "" {
				if t, err := time.Parse(time.RFC3339Nano, started); err == nil {
					m["elapsed"] = formatDurationSeconds(int64(time.Since(t).Seconds()))
				}
			}
		}
		printDetail(data, "Timer running", []Breadcrumb{
			breadcrumb("stop", "ponto timer stop", "Stop the timer"),
			breadcrumb("entries", "ponto entry list", "List entries"),
		})
		return nil
	},
}

var timerListCmd = &cobra.Command{
	Use:   "list",
	Short: "List every running timer",
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := domainClient()
		if err != nil {
			return err
		}
		resp, err := c.Get("/time_entries?running=true")
		if err != nil {
			return err
		}
		printList(enrichPresentation(resp.Data), entryColumns, fmt.Sprintf("%d running", dataCount(resp.Data)), []Breadcrumb{
			breadcrumb("stop", "ponto timer stop <id>", "Stop one of them"),
		})
		return nil
	},
}

func init() {
	rootCmd.AddCommand(timerCmd)
	timerCmd.AddCommand(timerStartCmd, timerStopCmd, timerStatusCmd, timerListCmd)
	timerStartCmd.Flags().Int("project", 0, "Project ID; use 0 for no project")
	timerStartCmd.Flags().Bool("no-project", false, "Start explicitly without a project")
	timerStartCmd.Flags().Int("task", 0, "Task ID")
	timerStartCmd.Flags().String("description", "", "Timer description")
}
