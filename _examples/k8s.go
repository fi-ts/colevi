package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/kubernetes/scheme"
	_ "k8s.io/client-go/plugin/pkg/client/auth"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/tools/remotecommand"
)

func getDefaultNamespace() (string, error) {
	kubeconfig := os.Getenv("KUBECONFIG")

	config, err := clientcmd.LoadFromFile(kubeconfig)
	if err != nil {
		return "", fmt.Errorf("failed to load k8s config: %s", err)
	}

	ns := config.Contexts[config.CurrentContext].Namespace

	if len(ns) == 0 {
		ns = "default"
	}

	return ns, nil
}

type Client struct {
	RestConfig *rest.Config
	Clientset  *kubernetes.Clientset
}

func getClient() (*Client, error) {
	kubeconfig := os.Getenv("KUBECONFIG")

	config, err := clientcmd.BuildConfigFromFlags("", kubeconfig)
	if err != nil {
		return nil, fmt.Errorf("failed to get k8s config: %s", err)
	}

	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("failed to get clientset: %s", err)
	}

	return &Client{
		RestConfig: config,
		Clientset:  clientset,
	}, nil
}

func getMaster(c *Client, ns string) (string, error) {
	pods, err := c.Clientset.CoreV1().Pods(ns).List(context.TODO(), metav1.ListOptions{
		LabelSelector: "spilo-role=master",
	})
	if err != nil {
		return "", fmt.Errorf("failed to get master pod: %s", err)
	}

	if len(pods.Items) == 0 {
		return "", fmt.Errorf("failed to find master pod")
	}

	return pods.Items[0].Name, nil
}

func execRemote(c *Client, ns, pod, container, input string, cmd []string, output io.Writer) error {
	req := c.Clientset.CoreV1().RESTClient().Post().
		Resource("pods").
		Namespace(ns).
		Name(pod).
		SubResource("exec")

	req.VersionedParams(&corev1.PodExecOptions{
		Command:   cmd,
		Container: container,
		Stdin:     true,
		Stdout:    true,
		Stderr:    true,
		TTY:       false,
	}, scheme.ParameterCodec)

	exec, err := remotecommand.NewSPDYExecutor(c.RestConfig, "POST", req.URL())
	if err != nil {
		return fmt.Errorf("cannot exec command: %w", err)
	}
	var stderr bytes.Buffer
	stdin := bytes.NewBufferString(input)
	ctx, cancel := context.WithTimeout(context.TODO(), 10*time.Minute)
	defer cancel()
	err = exec.StreamWithContext(ctx, remotecommand.StreamOptions{
		Stdout: output,
		Stderr: &stderr,
		Stdin:  stdin,
	})

	if err != nil {
		return fmt.Errorf("Error executing command in Pod (%q): %w", stderr.String(), err)
	}

	return nil

}
