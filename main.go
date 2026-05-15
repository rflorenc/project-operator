/*
Copyright 2021.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package main

import (
	"flag"
	"os"
	rt "runtime"
	"strings"

	bitproject "github.com/bit/project-operator/controllers/bitproject"
	bitprojectrequest "github.com/bit/project-operator/controllers/bitprojectrequest"
	"github.com/bit/project-operator/controllers/clusterrole"
	"github.com/bit/project-operator/controllers/config"
	"github.com/bit/project-operator/version"

	"go.uber.org/zap/zapcore"

	// Import all Kubernetes client auth plugins (e.g. Azure, GCP, OIDC, etc.)
	// to ensure that exec-entrypoint and run can make use of them.
	_ "k8s.io/client-go/plugin/pkg/client/auth"

	zap2 "go.uber.org/zap"
	"k8s.io/apimachinery/pkg/runtime"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/klog/v2"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/healthz"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"

	v2 "github.com/bit/project-operator/api/v2"
	//+kubebuilder:scaffold:imports
)

const (
	envLeaderElect         = "LEADER_ELECT"
	envNamespace           = "POD_NAMESPACE"
	envConfigConfigMapName = "CONFIG_CONFIGMAP_NAME"
	envSkipController      = "SKIP_CONTROLLER"
	envSkipWebhook         = "SKIP_WEBHOOK"
	envDisableJSONLog      = "DISABLE_JSON_LOG"
	envPrintPatchData      = "PRINT_PATCH_DATA"
)

var (
	scheme   = runtime.NewScheme()
	setupLog = ctrl.Log.WithName("setup")
)

func init() {
	utilruntime.Must(clientgoscheme.AddToScheme(scheme))

	utilruntime.Must(v2.AddToScheme(scheme))
	//+kubebuilder:scaffold:scheme
}

func main() {
	var metricsAddr string
	var probeAddr string
	flag.StringVar(&metricsAddr, "metrics-bind-address", ":8080", "The address the metric endpoint binds to.")
	flag.StringVar(&probeAddr, "health-probe-bind-address", ":8081", "The address the probe endpoint binds to.")

	// Use json encoder with iso timestamps
	encCfg := zap2.NewProductionEncoderConfig()
	encCfg.EncodeTime = zapcore.ISO8601TimeEncoder
	opts := zap.Options{
		Encoder: zapcore.NewJSONEncoder(encCfg),
	}
	opts.BindFlags(flag.CommandLine)
	flag.Parse()

	if strings.EqualFold(os.Getenv(envDisableJSONLog), "true") {
		opts.Encoder = zapcore.NewConsoleEncoder(encCfg)
	}

	ctrl.SetLogger(zap.New(zap.UseFlagOptions(&opts)))
	klog.SetLogger(ctrl.Log)

	setupLog.WithValues("version", version.Version, "build", version.Build, "golang", rt.Version()).Info("starting operator")

	mgr, err := ctrl.NewManager(ctrl.GetConfigOrDie(), ctrl.Options{
		Scheme:                 scheme,
		MetricsBindAddress:     metricsAddr,
		Port:                   9443,
		CertDir:                "certs",
		HealthProbeBindAddress: probeAddr,
		LeaderElection:         strings.EqualFold(os.Getenv(envLeaderElect), "true"),
		LeaderElectionID:       "project-operator.example.com",
	})
	if err != nil {
		setupLog.Error(err, "unable to start manager")
		os.Exit(1)
	}

	if err = (&config.ConfigReconciler{
		Reader: mgr.GetClient(),
		Log:    ctrl.Log.WithName("controllers").WithName("Config"),
	}).SetupWithManager(mgr, os.Getenv(envNamespace), os.Getenv(envConfigConfigMapName)); err != nil {
		setupLog.Error(err, "unable to create controller", "controller", "Config")
		os.Exit(1)
	}
	if !strings.EqualFold(os.Getenv(envSkipController), "true") {
		if err = (&bitprojectrequest.BITProjectRequestReconciler{
			Client: mgr.GetClient(),
			Log:    ctrl.Log.WithName("controllers").WithName("BITProjectRequest"),
		}).SetupWithManager(mgr); err != nil {
			setupLog.Error(err, "unable to create controller", "controller", "BITProjectRequest")
			os.Exit(1)
		}
		if err = (&bitproject.BITProjectReconciler{
			Client:         mgr.GetClient(),
			Log:            ctrl.Log.WithName("controllers").WithName("BITProject"),
			PrintPatchData: strings.EqualFold(os.Getenv(envPrintPatchData), "true"),
		}).SetupWithManager(mgr); err != nil {
			setupLog.Error(err, "unable to create controller", "controller", "BITProject")
			os.Exit(1)
		}
		if err = (&clusterrole.ClusterRoleReconciler{
			Client: mgr.GetClient(),
			Log:    ctrl.Log.WithName("controllers").WithName("ClusterRoleReconciler"),
		}).SetupWithManager(mgr); err != nil {
			setupLog.Error(err, "unable to create controller", "controller", "ClusterRoleReconciler")
			os.Exit(1)
		}
	} else {
		setupLog.Info("skipping controller setup")
	}

	if !strings.EqualFold(os.Getenv(envSkipWebhook), "true") {
		if err = (&v2.BITProject{}).SetupWebhookWithManager(mgr); err != nil {
			setupLog.Error(err, "unable to create webhook", "webhook", "BITProject")
			os.Exit(1)
		}
	} else {
		setupLog.Info("skipping webhook setup")
	}
	//+kubebuilder:scaffold:builder

	if err := mgr.AddHealthzCheck("healthz", healthz.Ping); err != nil {
		setupLog.Error(err, "unable to set up health check")
		os.Exit(1)
	}
	if err := mgr.AddReadyzCheck("readyz", healthz.Ping); err != nil {
		setupLog.Error(err, "unable to set up ready check")
		os.Exit(1)
	}

	setupLog.Info("starting manager")
	if err := mgr.Start(ctrl.SetupSignalHandler()); err != nil {
		setupLog.Error(err, "problem running manager")
		os.Exit(1)
	}
}
