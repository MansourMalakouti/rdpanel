import type { Component, ComponentType, ReactElement, ReactNode } from "react";

type SwaggerReact = Pick<typeof import("react"), "Children" | "cloneElement" | "createElement" | "isValidElement">;
type SwaggerControl = new (...args: never[]) => Component & { render(): ReactNode };

type Labels = {
  authorize: string;
  tryOut: string;
  cancel: string;
  reset: string;
  execute: string;
};

/** Wrap Swagger UI's `info .description` block in a collapsed-by-default `<details>` guide. */
export function collapsibleInfoGuide(summaryLabel: string) {
  return ({ React }: { React: SwaggerReact }) => {
    function wrapDescription(node: ReactNode): ReactNode {
      if (!React.isValidElement(node)) return node;
      const element = node as ReactElement<{ className?: string; children?: ReactNode }>;
      const classes = typeof element.props.className === "string" ? element.props.className.split(/\s+/) : [];
      if (classes.includes("description")) {
        return React.createElement(
          "details",
          { className: "apidocs-guide" },
          React.createElement("summary", { className: "apidocs-guide-summary" }, summaryLabel),
          element,
        );
      }
      if (element.props.children == null) return node;
      return React.cloneElement(element, undefined, React.Children.map(element.props.children, wrapDescription));
    }

    const wrapInfo = (Original: ComponentType<Record<string, unknown>> | SwaggerControl) => {
      const proto = Original.prototype as { render?: unknown } | undefined;
      if (proto && typeof proto.render === "function") {
        return class extends (Original as SwaggerControl) {
          render() {
            return wrapDescription(super.render());
          }
        };
      }
      return (props: Record<string, unknown>) =>
        wrapDescription((Original as (p: Record<string, unknown>) => ReactNode)(props));
    };

    return { wrapComponents: { info: wrapInfo } };
  };
}

/** Translate the pinned Swagger UI controls through its component plug-in API.
 * Keep the original buttons, handlers, validation and authorization popup.
 */
export function translateSwaggerControls(labels: Labels) {
  const copy = new Map([
    ["Authorize", labels.authorize],
    ["Try it out", labels.tryOut],
    ["Cancel", labels.cancel],
    ["Reset", labels.reset],
    ["Execute", labels.execute],
  ]);
  return ({ React }: { React: SwaggerReact }) => {
    function translate(node: ReactNode): ReactNode {
      if (typeof node === "string") return copy.get(node.trim()) ?? node;
      if (!React.isValidElement(node) || typeof node.type !== "string") return node;
      const element = node as ReactElement<{ children?: ReactNode }>;
      if (element.props.children == null) return node;
      return React.cloneElement(element, undefined, React.Children.map(element.props.children, translate));
    }

    const localize = (Original: SwaggerControl) =>
      class extends Original {
        render() {
          return translate(super.render());
        }
      };

    return { wrapComponents: { authorizeBtn: localize, TryItOutButton: localize, execute: localize } };
  };
}
