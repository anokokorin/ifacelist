package main

import (
	"fmt"
	"io"
	"net"
	"sort"
	"strings"
	"text/tabwriter"
)

type iface struct {
	Name  string
	Up    bool
	MTU   int
	Addrs []string
}

func collectInterfaces() ([]iface, error) {
	items, err := net.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("list interfaces: %w", err)
	}
	records := make([]iface, 0, len(items))
	for _, item := range items {
		addresses, err := item.Addrs()
		if err != nil {
			return nil, fmt.Errorf("read addresses for %s: %w", item.Name, err)
		}
		addrs := make([]string, 0, len(addresses))
		for _, address := range addresses {
			addrs = append(addrs, address.String())
		}
		sort.Strings(addrs)
		records = append(records, iface{
			Name:  item.Name,
			Up:    item.Flags&net.FlagUp != 0,
			MTU:   item.MTU,
			Addrs: addrs,
		})
	}
	sort.Slice(records, func(i, j int) bool {
		return records[i].Name < records[j].Name
	})
	return records, nil
}

func filterUp(records []iface, upOnly bool) []iface {
	if !upOnly {
		return records
	}
	filtered := make([]iface, 0, len(records))
	for _, record := range records {
		if record.Up {
			filtered = append(filtered, record)
		}
	}
	return filtered
}

func stateName(up bool) string {
	if up {
		return "up"
	}
	return "down"
}

func writeTable(out io.Writer, records []iface, header bool) error {
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	if header {
		fmt.Fprintln(w, "NAME\tSTATE\tMTU\tADDRESSES")
	}
	for _, record := range records {
		addresses := "-"
		if len(record.Addrs) > 0 {
			addresses = strings.Join(record.Addrs, ", ")
		}
		fmt.Fprintf(w, "%s\t%s\t%d\t%s\n", record.Name, stateName(record.Up), record.MTU, addresses)
	}
	return w.Flush()
}
