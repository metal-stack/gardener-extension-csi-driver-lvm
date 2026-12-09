package imagevector

import (
	"github.com/gardener/gardener/pkg/utils/imagevector"
	"k8s.io/apimachinery/pkg/util/runtime"

	"github.com/metal-stack/gardener-extension-csi-driver-lvm/charts"
)

var imageVector imagevector.ImageVector

func init() {
	var (
		caBundle *imagevector.CABundle
		err      error
	)

	imageVector, caBundle, err = imagevector.Read([]byte(charts.ImagesYAML))
	runtime.Must(err)

	imageVector, _, err = imagevector.WithEnvOverride(imageVector, caBundle, imagevector.OverrideEnv)
	runtime.Must(err)
}

// ImageVector is the image vector that contains all the needed images.
func ImageVector() imagevector.ImageVector {
	return imageVector
}
