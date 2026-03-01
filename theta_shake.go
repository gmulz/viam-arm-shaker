package armshaker

import (
	"context"
	"errors"
	"math"

	"go.viam.com/rdk/components/arm"
	"go.viam.com/rdk/logging"
	"go.viam.com/rdk/referenceframe"
	"go.viam.com/rdk/resource"
	generic "go.viam.com/rdk/services/generic"
)

var (
	Service          = resource.NewModel("grant-dev", "arm-shaker", "theta-shake-service")
	errUnimplemented = errors.New("unimplemented")
)

func init() {
	resource.RegisterService(generic.API, Service,
		resource.Registration[resource.Resource, *Config]{
			Constructor: newArmShakerService,
		},
	)
}

type Config struct {
	/*
		Put config attributes here. There should be public/exported fields
		with a `json` parameter at the end of each attribute.

		Example config struct:
			type Config struct {
				Pin   string `json:"pin"`
				Board string `json:"board"`
				MinDeg *float64 `json:"min_angle_deg,omitempty"`
			}

		If your model does not need a config, replace *Config in the init
		function with resource.NoNativeConfig
	*/
	Arm    string                 `json:"arm"`
	Theta  float64                `json:"theta"`
	Joint  *int                   `json:"joint,omitempty"`
	Shakes *int                   `json:"shakes,omitempty"`
	Extra  map[string]interface{} `json:"extra_move_args,omitempty"`
}

// Validate ensures all parts of the config are valid and important fields exist.
// Returns three values:
//  1. Required dependencies: other resources that must exist for this resource to work.
//  2. Optional dependencies: other resources that may exist but are not required.
//  3. An error if any Config fields are missing or invalid.
//
// The `path` parameter indicates
// where this resource appears in the machine's JSON configuration
// (for example, "components.0"). You can use it in error messages
// to indicate which resource has a problem.
func (cfg *Config) Validate(path string) ([]string, []string, error) {
	// Add config validation code here
	if cfg.Arm == "" {
		return nil, nil, errors.New("arm is required")
	}
	return []string{cfg.Arm}, nil, nil
}

type armShakerService struct {
	resource.AlwaysRebuild

	name resource.Name

	logger logging.Logger
	cfg    *Config

	cancelCtx  context.Context
	cancelFunc func()

	arm       arm.Arm
	theta     float64
	joint     int
	numShakes int
	extra     map[string]interface{}
}

func newArmShakerService(ctx context.Context, deps resource.Dependencies, rawConf resource.Config, logger logging.Logger) (resource.Resource, error) {
	conf, err := resource.NativeConfig[*Config](rawConf)
	if err != nil {
		return nil, err
	}

	return NewService(ctx, deps, rawConf.ResourceName(), conf, logger)

}

func NewService(ctx context.Context, deps resource.Dependencies, name resource.Name, conf *Config, logger logging.Logger) (resource.Resource, error) {

	cancelCtx, cancelFunc := context.WithCancel(context.Background())

	arm, err := arm.FromProvider(deps, conf.Arm)
	if err != nil {
		return nil, err
	}
	jointPositions, err := arm.JointPositions(ctx, map[string]interface{}{})
	if err != nil {
		return nil, err
	}

	thetaConfig := conf.Theta
	if thetaConfig == 0 {
		thetaConfig = 3
	}

	jointConfig := conf.Joint
	lastJoint := len(jointPositions) - 1
	if jointConfig == nil {
		jointConfig = &lastJoint
	}

	numShakes := 20
	shakesConfig := conf.Shakes
	if shakesConfig != nil {
		numShakes = *shakesConfig
	}

	extra := conf.Extra
	if extra == nil {
		extra = map[string]interface{}{}
	}

	s := &armShakerService{
		name:       name,
		logger:     logger,
		cfg:        conf,
		cancelCtx:  cancelCtx,
		cancelFunc: cancelFunc,
		arm:        arm,
		theta:      math.Pi * thetaConfig / 180,
		joint:      *jointConfig,
		numShakes:  numShakes,
		extra:      extra,
	}
	return s, nil
}

func (s *armShakerService) Name() resource.Name {
	return s.name
}

func (s *armShakerService) DoCommand(ctx context.Context, cmd map[string]interface{}) (map[string]interface{}, error) {

	if _, ok := cmd["shake_arm"]; ok {
		return nil, s.thetaShake(ctx)
	}
	return map[string]interface{}{}, errors.New("unsupported command")
}

func (s *armShakerService) thetaShake(ctx context.Context) error {
	initialPosition, err := s.arm.JointPositions(ctx, map[string]interface{}{})
	if err != nil {
		return err
	}

	// rotate the last joint in the chain by 5 degrees
	shakePosition1 := make([]referenceframe.Input, len(initialPosition))
	shakePosition2 := make([]referenceframe.Input, len(initialPosition))

	copy(shakePosition1, initialPosition)
	copy(shakePosition2, initialPosition)
	shakePosition1[s.joint] = initialPosition[s.joint] + 3*math.Pi/180
	shakePosition2[s.joint] = initialPosition[s.joint] - 3*math.Pi/180

	// shake
	for i := 0; i < s.numShakes; i++ {
		if i%2 == 0 {
			err := s.arm.MoveToJointPositions(ctx, shakePosition1, s.extra)
			if err != nil {
				return err
			}
		} else {
			err := s.arm.MoveToJointPositions(ctx, shakePosition2, s.extra)
			if err != nil {
				return err
			}
		}
	}

	// move to the target position
	err = s.arm.MoveToJointPositions(ctx, initialPosition, s.extra)
	if err != nil {
		return err
	}
	return nil
}

func (s *armShakerService) Close(context.Context) error {
	// Put close code here
	s.cancelFunc()
	return nil
}
