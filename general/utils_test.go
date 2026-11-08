package general_test

import (
	"fmt"

	"github.com/mandelsoft/goutils/general"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type Struct struct{}

type TypedError struct{}

func (*TypedError) Error() string { return "typed" }

var _ = Describe("Test Environment", func() {
	Context("Optional", func() {
		p := &Struct{}

		It("given", func() {
			Expect(general.Optional(0, 1)).To(Equal(0))
			Expect(general.Optional(nil, p)).To(BeIdenticalTo(p))
			Expect(general.Optional(1)).To(Equal(1))
			Expect(general.Optional(p)).To(BeIdenticalTo(p))
			Expect(general.Optional[int]()).To(Equal(0))
			Expect(general.Optional[*Struct]()).To(BeNil())
		})

		It("non-zero", func() {
			Expect(general.OptionalNonZero(0, 1)).To(Equal(1))
			Expect(general.OptionalNonZero(nil, p)).To(BeIdenticalTo(p))
			Expect(general.OptionalNonZero(1)).To(Equal(1))
			Expect(general.OptionalNonZero("", "a")).To(Equal("a"))
			Expect(general.OptionalNonZero(p)).To(BeIdenticalTo(p))
			Expect(general.OptionalNonZero[int]()).To(Equal(0))
			Expect(general.OptionalNonZero[*Struct]()).To(BeNil())
		})

		It("non-zero for interface types", func() {
			var typed *TypedError
			err := fmt.Errorf("x")
			Expect(general.OptionalNonZero[error](nil, err)).To(BeIdenticalTo(err))
			Expect(general.OptionalNonZero[error](nil, nil)).To(BeNil())
			Expect(general.OptionalNonZero[error](typed, err)).To(BeIdenticalTo(err))
			Expect(general.OptionalNonZero[any](nil, 5)).To(Equal(5))
			Expect(general.OptionalNonZero[any](0, 5)).To(Equal(5))
		})
	})

	Context("IsZero", func() {
		It("detects nil and zero values", func() {
			var typed *TypedError
			var err error
			Expect(general.IsZero(nil)).To(BeTrue())
			Expect(general.IsZero(err)).To(BeTrue())
			Expect(general.IsZero(typed)).To(BeTrue())
			Expect(general.IsZero(0)).To(BeTrue())
			Expect(general.IsZero("")).To(BeTrue())
			Expect(general.IsZero(Struct{})).To(BeTrue())
			Expect(general.IsZero([]int(nil))).To(BeTrue())
		})

		It("detects non-zero values", func() {
			Expect(general.IsZero(1)).To(BeFalse())
			Expect(general.IsZero("a")).To(BeFalse())
			Expect(general.IsZero(&Struct{})).To(BeFalse())
			Expect(general.IsZero([]int{})).To(BeFalse())
			Expect(general.IsZero(fmt.Errorf("x"))).To(BeFalse())
		})
	})

	Context("OptionalDefaulted", func() {
		d := &Struct{}
		p := &Struct{}

		It("given", func() {
			Expect(general.OptionalDefaulted(5, 0, 1)).To(Equal(0))
			Expect(general.OptionalDefaulted(d, nil, p)).To(BeIdenticalTo(p))
			Expect(general.OptionalDefaulted(5, 1)).To(Equal(1))
			Expect(general.OptionalDefaulted(d, p)).To(BeIdenticalTo(p))
			Expect(general.OptionalDefaulted[int](5)).To(Equal(5))
			Expect(general.OptionalDefaulted[*Struct](d)).To(BeIdenticalTo(d))
		})

		It("non-zero", func() {
			Expect(general.OptionalNonZeroDefaulted(5, 0, 1)).To(Equal(1))
			Expect(general.OptionalNonZeroDefaulted(d, nil, p)).To(BeIdenticalTo(p))
			Expect(general.OptionalNonZeroDefaulted(5, 1)).To(Equal(1))
			Expect(general.OptionalNonZeroDefaulted(d, p)).To(BeIdenticalTo(p))
			Expect(general.OptionalNonZeroDefaulted[int](5)).To(Equal(5))
			Expect(general.OptionalNonZeroDefaulted[*Struct](d)).To(BeIdenticalTo(d))
		})

		It("non-zero for interface types", func() {
			var typed *TypedError
			def := fmt.Errorf("default")
			err := fmt.Errorf("x")
			Expect(general.OptionalNonZeroDefaulted[error](def, nil, err)).To(BeIdenticalTo(err))
			Expect(general.OptionalNonZeroDefaulted[error](def, typed, err)).To(BeIdenticalTo(err))
			Expect(general.OptionalNonZeroDefaulted[error](def, typed)).To(BeIdenticalTo(def))
			Expect(general.OptionalNonZeroDefaulted[any](5, 0)).To(Equal(5))
		})
	})
})
