package informer

import (
	"context"
	"errors"
	"github.com/golang/glog"
	"github.com/sirupsen/logrus"
	kubeproberv1 "gitlab.myhexin.com/k8s/kubeprober/pkg/apis/kubeprober/v1"
	api_v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/watch"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/cache"
)

func NewPodInformer(client *kubernetes.Clientset, dynamicClient dynamic.Interface, stopCh <-chan struct{}) (cache.SharedIndexInformer, error) {
	informer := cache.NewSharedIndexInformer(
		&cache.ListWatch{
			ListFunc: func(options metav1.ListOptions) (runtime.Object, error) {
				return client.CoreV1().Pods(metav1.NamespaceAll).List(context.Background(), options)
			},
			WatchFunc: func(options metav1.ListOptions) (watch.Interface, error) {
				glog.Info("informer Watch success")
				return client.CoreV1().Pods(metav1.NamespaceAll).Watch(context.Background(), options)
			},
		},
		&api_v1.Pod{},
		0, // Skip resync
		cache.Indexers{},
	)
	informer.AddEventHandler(NewPodHandler(client, dynamicClient))
	go informer.Run(stopCh)
	ok := cache.WaitForCacheSync(stopCh, informer.HasSynced)
	if !ok {
		return nil, errors.New("failed to start informer")
	}
	return informer, nil
}

type PodHandler interface {
	OnAdd(*api_v1.Pod)
	OnUpdate(*api_v1.Pod, *api_v1.Pod)
	OnDelete(*api_v1.Pod)
}

type podHandler struct {
	handler       PodHandler
	client        *kubernetes.Clientset
	dynamicClient dynamic.Interface
}

func NewPodHandler(client *kubernetes.Clientset, dynamicClient dynamic.Interface) cache.ResourceEventHandler {
	p := podHandler{
		client:        client,
		dynamicClient: dynamicClient,
	}

	return cache.ResourceEventHandlerFuncs{
		AddFunc:    p.OnAdd,
		UpdateFunc: p.OnUpdate,
		DeleteFunc: p.OnDelete,
	}
}

func (p *podHandler) OnAdd(obj interface{}) {
	return
}

func (p *podHandler) OnUpdate(oldObj, newObj interface{}) {
	pod, ok := newObj.(*api_v1.Pod)
	if !ok {
		return
	}
	if probeName, exist := pod.Labels["kubeprober.erda.cloud/probe-name"]; exist {
		if !(pod.Status.Phase == api_v1.PodSucceeded || pod.Status.Phase == api_v1.PodFailed || pod.Status.Phase == api_v1.PodUnknown) {
			return
		}
		gvr := schema.GroupVersionResource{
			Group:    "kubeprober.erda.cloud",
			Version:  "v1",
			Resource: "probes",
		}
		probe, err := p.dynamicClient.Resource(gvr).Namespace(pod.Namespace).Get(context.Background(), probeName, metav1.GetOptions{})
		if err != nil {
			logrus.Infof("get probe %v/%s failed: %v", pod.Namespace, probeName, err.Error())
			return
		}
		probeObj := new(kubeproberv1.Probe)
		err = runtime.DefaultUnstructuredConverter.FromUnstructured(probe.UnstructuredContent(), probeObj)
		if err != nil {
			logrus.Infof("decode probe %v/%s failed: %v", pod.Namespace, probeName, err.Error())
			return
		}
		probeObj.Status.Phase = kubeproberv1.OnceProbeDonePhase
		newProbe, _ := runtime.DefaultUnstructuredConverter.ToUnstructured(probeObj)
		_, err = p.dynamicClient.Resource(gvr).Update(context.Background(), &unstructured.Unstructured{Object: newProbe}, metav1.UpdateOptions{})
		if err != nil {
			logrus.Infof("update probe %v/%s status failed: %v", pod.Namespace, probeName, err.Error())
		}
	} else {
		return
	}
}

func (p *podHandler) OnDelete(obj interface{}) {
	pod, ok := obj.(*api_v1.Pod)
	if !ok {
		return
	}
	if probeName, exist := pod.Labels["kubeprober.erda.cloud/probe-name"]; exist {
		gvr := schema.GroupVersionResource{
			Group:    "kubeprober.erda.cloud",
			Version:  "v1",
			Resource: "probes",
		}
		probe, err := p.dynamicClient.Resource(gvr).Namespace(pod.Namespace).Get(context.Background(), probeName, metav1.GetOptions{})
		if err != nil {
			logrus.Infof("get probe %v/%s failed: %v", pod.Namespace, probeName, err.Error())
			return
		}
		probeObj := new(kubeproberv1.Probe)
		err = runtime.DefaultUnstructuredConverter.FromUnstructured(probe.UnstructuredContent(), probeObj)
		if err != nil {
			logrus.Infof("decode probe %v/%s failed: %v", pod.Namespace, probeName, err.Error())
			return
		}
		probeObj.Status.Phase = kubeproberv1.OnceProbeDonePhase
		newProbe, _ := runtime.DefaultUnstructuredConverter.ToUnstructured(probeObj)
		_, err = p.dynamicClient.Resource(gvr).Update(context.Background(), &unstructured.Unstructured{Object: newProbe}, metav1.UpdateOptions{})
		if err != nil {
			logrus.Infof("update probe %v/%s status failed: %v", pod.Namespace, probeName, err.Error())
		}
	} else {
		return
	}
}
