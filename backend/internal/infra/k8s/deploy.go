package k8s

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	v1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/serializer/yaml"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/discovery"
	"k8s.io/client-go/discovery/cached/memory"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/restmapper"
	"k8s.io/client-go/tools/clientcmd"
)

const (
	FieldManager = "educode"
)

var (
	decUnstructured = yaml.NewDecodingSerializer(unstructured.UnstructuredJSONScheme)
)

type IDeployer interface {
	Apply(ctx context.Context, renderedYaml string) error
	Delete(ctx context.Context, renderedYaml string, force bool) error
}

type deployer struct {
	dynClient  dynamic.Interface
	kubeClient kubernetes.Interface
	restMapper meta.RESTMapper
}

func NewDeployer() IDeployer {
	var cfg *rest.Config
	var err error

	kubeconfig := g.Cfg().MustGet(context.Background(), "kubernetes.kubeconfig", "").String()
	if kubeconfig != "" {
		g.Log().Info(context.Background(), "Using kubeconfig from file:", kubeconfig)
		cfg, err = clientcmd.BuildConfigFromFlags("", kubeconfig)
	} else {
		g.Log().Info(context.Background(), "Using in-cluster config")
		cfg, err = rest.InClusterConfig()
	}
	if err != nil {
		panic(err)
	}

	dynClient, err := dynamic.NewForConfig(cfg)
	if err != nil {
		panic(err)
	}

	kubeClient, err := kubernetes.NewForConfig(cfg)
	if err != nil {
		panic(err)
	}

	dc, err := discovery.NewDiscoveryClientForConfig(cfg)
	if err != nil {
		panic(err)
	}

	mapper := restmapper.NewDeferredDiscoveryRESTMapper(memory.NewMemCacheClient(dc))

	return &deployer{
		dynClient:  dynClient,
		kubeClient: kubeClient,
		restMapper: mapper,
	}
}

func (d *deployer) Apply(ctx context.Context, renderedYaml string) error {
	g.Log().Debugf(ctx, "apply yaml:\n%s", renderedYaml)

	docs := splitYAML(renderedYaml)

	for _, doc := range docs {
		obj := &unstructured.Unstructured{}

		// yaml -> group version kind
		_, gvk, err := decUnstructured.Decode([]byte(doc), nil, obj)
		if err != nil {
			g.Log().Warningf(ctx, "Failed to decode YAML doc during deletion, skipping: %v\n%s", err, doc)
			continue
		}

		if obj.GetNamespace() != "" {
			err = d.ensureNamespace(ctx, obj.GetNamespace())
			if err != nil {
				return gerror.Wrapf(err, "failed to ensure namespace: \n%s", doc)
			}
		}

		// gvk -> mapping(resource)
		mapping, err := d.restMapper.RESTMapping(gvk.GroupKind(), gvk.Version)
		if err != nil {
			return gerror.Wrapf(err, "failed to get REST mapping for GVK: %v", gvk)
		}

		var dr dynamic.ResourceInterface
		if mapping.Scope.Name() == meta.RESTScopeNameNamespace {
			// namespaced resources
			if obj.GetNamespace() == "" {
				return gerror.Newf("namespace is required for namespaced resource %s/%s", obj.GetKind(), obj.GetName())
			}
			dr = d.dynClient.Resource(mapping.Resource).Namespace(obj.GetNamespace())
		} else {
			// cluster-scoped resources
			dr = d.dynClient.Resource(mapping.Resource)
		}

		// create when not find, patch when find
		opts := metav1.PatchOptions{
			FieldManager: FieldManager,
		}

		g.Log().Infof(ctx, "Applying %s/%s in namespace %s", obj.GetKind(), obj.GetName(), obj.GetNamespace())
		_, err = dr.Patch(ctx, obj.GetName(), types.ApplyPatchType, []byte(doc), opts)

		if apierrors.IsInvalid(err) && isImmutableError(err) {
			g.Log().Warningf(ctx, "Immutable field change detected for %s/%s. Attempting delete-and-recreate.", obj.GetKind(), obj.GetName())

			deletePolicy := metav1.DeletePropagationBackground
			if err := dr.Delete(ctx, obj.GetName(), metav1.DeleteOptions{PropagationPolicy: &deletePolicy}); err != nil {
				return gerror.Wrapf(err, "failed to delete object for recreate: %s/%s", obj.GetKind(), obj.GetName())
			}

			_, err = dr.Patch(ctx, obj.GetName(), types.ApplyPatchType, []byte(doc), opts)
		}

		if err != nil {
			return gerror.Wrapf(err, "failed to apply object %s/%s", obj.GetKind(), obj.GetName())
		}
	}
	return nil
}

func (d *deployer) Delete(ctx context.Context, renderedYaml string, force bool) error {
	docs := splitYAML(renderedYaml)

	for i := len(docs) - 1; i >= 0; i-- {
		doc := docs[i]
		obj := &unstructured.Unstructured{}

		// yaml -> group version kind
		_, gvk, err := decUnstructured.Decode([]byte(doc), nil, obj)
		if err != nil {
			g.Log().Warningf(ctx, "Failed to decode YAML doc during deletion, skipping: %v\n%s", err, doc)
			continue
		}

		// gvk -> mapping(resource)
		mapping, err := d.restMapper.RESTMapping(gvk.GroupKind(), gvk.Version)
		if err != nil {
			if force {
				continue
			} else {
				return gerror.Wrapf(err, "failed to get REST mapping for GVK: %v", gvk)
			}
		}

		var dr dynamic.ResourceInterface
		if mapping.Scope.Name() == meta.RESTScopeNameNamespace {
			// namespaced resources
			if obj.GetNamespace() == "" {
				if force {
					continue
				} else {
					return gerror.Newf("namespace is required for namespaced resource %s/%s", obj.GetKind(), obj.GetName())
				}
			}
			dr = d.dynClient.Resource(mapping.Resource).Namespace(obj.GetNamespace())
		} else {
			// cluster-scoped resources
			dr = d.dynClient.Resource(mapping.Resource)
		}

		g.Log().Infof(ctx, "Deleting %s/%s in namespace %s", obj.GetKind(), obj.GetName(), obj.GetNamespace())
		deletePolicy := metav1.DeletePropagationBackground
		err = dr.Delete(ctx, obj.GetName(), metav1.DeleteOptions{
			PropagationPolicy: &deletePolicy,
		})

		if err != nil && !apierrors.IsNotFound(err) {
			if force {
				continue
			} else {
				return gerror.Wrapf(err, "failed to delete object %s/%s", obj.GetKind(), obj.GetName())
			}
		}
	}
	return nil
}

func (d *deployer) ensureNamespace(ctx context.Context, name string) error {
	if name == "" || name == "default" {
		return nil
	}
	_, err := d.kubeClient.CoreV1().Namespaces().Get(ctx, name, metav1.GetOptions{})
	if err == nil {
		return nil
	}
	if !apierrors.IsNotFound(err) {
		return gerror.Wrapf(err, "failed to get namespace %s", name)
	}

	g.Log().Infof(ctx, "Namespace %s not found, creating it.", name)
	ns := &v1.Namespace{
		ObjectMeta: metav1.ObjectMeta{
			Name: name,
			Labels: map[string]string{
				"creater": FieldManager,
			},
		},
	}
	_, err = d.kubeClient.CoreV1().Namespaces().Create(ctx, ns, metav1.CreateOptions{})
	if err != nil && !apierrors.IsAlreadyExists(err) {
		return gerror.Wrapf(err, "failed to create namespace %s", name)
	}
	return nil
}

func splitYAML(all string) []string {
	parts := strings.Split(all, "\n---")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if s := strings.TrimSpace(p); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func isImmutableError(err error) bool {
	return strings.Contains(strings.ToLower(err.Error()), "immutable")
}
