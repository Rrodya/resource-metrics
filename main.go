package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/olekukonko/tablewriter"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"

	"k8s.io/metrics/pkg/client/clientset/versioned"
)

func main() {
	namespace := flag.String("namespace", "default", "Kubernetes namespace")
	resource := flag.String("resource", "cpu", "Resource to monitor: cpu or memory")
	topN := flag.Int("top", 5, "Number of top pods to display")
	sortOrder := flag.String("sort", "desc", "Sort order: desc or asc")
	flag.Parse()

	config, err := clientcmd.BuildConfigFromFlags("", clientcmd.RecommendedHomeFile)
	if err != nil {
		fmt.Printf("Error building kubeconfig: %v\n", err)
		os.Exit(1)
	}

	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		fmt.Printf("Error creating configset: %v\n", err)
		os.Exit(1)
	}

	metricsclientset, err := versioned.NewForConfig(config)
	if err != nil {
		fmt.Printf("Error creating metrics clientset: %v\n", err)
		os.Exit(1)
	}

	pods, err := clientset.CoreV1().Pods(*namespace).List(context.TODO(), v1.ListOptions{})
	if err != nil {
		fmt.Printf("Error listing pods: %v\n", err)
		os.Exit(1)
	}

	type PodMetric struct {
		Name  string
		Usage int64
		Unit  string
	}

	var podMetrics []PodMetric

	for _, pod := range pods.Items {
		podMetricsResp, err := metricsclientset.MetricsV1beta1().PodMetricses(*namespace).Get(context.TODO(), pod.Name, v1.GetOptions{})
		if err != nil {
			continue
		}

		var totalUsage int64
		unit := ""
		for _, container := range podMetricsResp.Containers {
			switch *resource {
			case "cpu":
				totalUsage += container.Usage.Cpu().MilliValue()
				unit = "m"
			case "memory":
				totalUsage += container.Usage.Memory().Value() / (1024 * 1024)
				unit = "Mi"
			}
		}
		if totalUsage > 0 {
			podMetrics = append(podMetrics, PodMetric{Name: pod.Name, Usage: totalUsage, Unit: unit})
		}
	}

	sort.Slice(podMetrics, func(i, j int) bool {
		if *sortOrder == "asc" {
			return podMetrics[i].Usage < podMetrics[j].Usage
		}
		return podMetrics[i].Usage > podMetrics[j].Usage
	})

	if len(podMetrics) > *topN {
		podMetrics = podMetrics[:*topN]
	}

	if len(podMetrics) == 0 {
		fmt.Printf("No pods with metrics found in namespace %s\n", *namespace)
		os.Exit(0)
	}
	table := tablewriter.NewWriter(os.Stdout)

	table.Header([]string{"Pod Name", strings.ToUpper(*resource) + " Usage (" + podMetrics[0].Unit + ")"})
	for _, pm := range podMetrics {
		table.Append([]string{pm.Name, strconv.FormatInt(pm.Usage, 10)})
	}

	table.Render()

}
