package main

import (
	"bytes"
	"context"
	"fmt"
	"io"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/remotecommand"
)

// Kubepipe implements colevi.Pipe
type Kubepipe struct {
	client                    *Client
	pod, container, ns, input string
	stderr                    io.Writer
	cmd                       []string
	ctx                       context.Context
}

func NewKubepipe(c *Client, pod, container, ns, input string) *Kubepipe {
	return &Kubepipe{
		client:    c,
		pod:       pod,
		container: container,
		ns:        ns,
		input:     input,
	}
}

func (k *Kubepipe) SetContext(c context.Context) {
	k.ctx = c
}

func (k *Kubepipe) SetStdin(s string) {
	k.input = s
}

func (k *Kubepipe) SetStderr(w io.Writer) {
	k.stderr = w
}

func (k *Kubepipe) SetEnv(e []string) {}

func (k *Kubepipe) SetCmd(c []string) {
	k.cmd = c
}

func (k *Kubepipe) Output() ([]byte, error) {
	req := k.client.Clientset.CoreV1().RESTClient().Post().
		Resource("pods").
		Namespace(k.ns).
		Name(k.pod).
		SubResource("exec")

	req.VersionedParams(&corev1.PodExecOptions{
		Command:   k.cmd,
		Container: k.container,
		Stdin:     true,
		Stdout:    true,
		Stderr:    true,
		TTY:       false,
	}, scheme.ParameterCodec)

	exec, err := remotecommand.NewSPDYExecutor(k.client.RestConfig, "POST", req.URL())
	if err != nil {
		return nil, fmt.Errorf("failed to k8s exec command: %w", err)
	}

	stdin := bytes.NewBufferString(k.input)
	var out bytes.Buffer

	err = exec.StreamWithContext(k.ctx, remotecommand.StreamOptions{
		Stdout: &out,
		Stderr: k.stderr,
		Stdin:  stdin,
	})
	if err != nil {
		return nil, err
	}

	return out.Bytes(), nil
}
