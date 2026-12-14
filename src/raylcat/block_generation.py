import json
import logging

from .spec_loader import SpecLoader
from .types import (
    AccessFunctionArgument,
    AccessVariable,
    BlockCall,
    BlockSpec,
    CustomBlockDeclaration,
    Expression,
    ForeverStatement,
    IfElseStatement,
    IfStatement,
    MenuValue,
    NumberLiteral,
    ProcedureCall,
    RepeatStatement,
    RepeatUntilStatement,
    Statement,
    StringLiteral,
    TraditionalStatement,
    ValueType,
    WaitUntilStatement,
)

logger = logging.getLogger(__name__)

SPECIAL_CASE_OPCODES = [
    "motion_glideto",
    "control_wait",
    "motion_glidesecstoxy",
]


class BlockGeneration:
    """Mega class that contains all the logic for generating go code from blocks"""

    def __init__(self, scratchISA_prefix: str):
        self.scratchISA_prefix: str = scratchISA_prefix
        self.spec_loader: SpecLoader = SpecLoader()
        self.specs: dict[str, BlockSpec] = self.spec_loader.get_specs()

    def generate_expression(self, expression: Expression) -> str:
        """Generate go code for different expression types"""
        if isinstance(expression, (StringLiteral, MenuValue)):
            return f"{self.scratchISA_prefix}.ValueFromString({json.dumps(str(expression.value), ensure_ascii=False)})"
        elif isinstance(expression, NumberLiteral):
            return f"{self.scratchISA_prefix}.ValueFromFloat64(float64({expression.value}))"
        elif isinstance(expression, BlockCall):
            return self.generate_block_call(expression)
        elif isinstance(expression, AccessVariable):
            return f"{self.scratchISA_prefix}.GetVariableValue(sprite, context, {json.dumps(str(expression.variable_name), ensure_ascii=False)})"
        elif isinstance(expression, AccessFunctionArgument):  # pyright: ignore[reportUnnecessaryIsInstance]
            return expression.argument_name
        else:
            raise TypeError(
                f"Unimplemented Expression type {type(expression)} in generate_expression()"
            )  # pyright: ignore[reportUnreachable]

    def generate_block_call(self, block_call: BlockCall) -> str:
        """generate go code for calling a scratch function with arguments: Wants, Inputs, Fields"""
        try:
            block_call_str = (
                f"{self.scratchISA_prefix}.{self.specs[block_call.opcode].go_func}("
            )
        except KeyError:
            raise KeyError(
                f"{block_call.opcode} - Couldn't loop up in block_specs.json, it probably hasn't been implemented yet."
            )
        args: list[str] = []
        wants = self.specs[block_call.opcode].wants
        if not wants is None:
            args.extend(wants)
        if not block_call.inputs is None:
            for input_expression in block_call.inputs.values():
                args.append(self.generate_expression(input_expression))
        if not block_call.fields is None:
            for field_expression in block_call.fields.values():
                args.append(self.generate_expression(field_expression))
        block_call_str += ", ".join(args)
        block_call_str += ")"
        return block_call_str

    def generate_stack(self, stack: list[Statement], warp: bool = False) -> str:
        """Generate multiline go code from a list of statements. Used to transpile the mouth of an if statement, for example."""
        stack_list: list[str] = []
        for statement in stack:
            stack_list.append(self.generate_statement(statement, warp))
        return "\n".join(stack_list)

    def generate_statement(self, statement: Statement, warp: bool = True) -> str:
        """Generate go code for just 1 statement. Handles if/else/while blocks too."""
        statement_list: list[str] = []
        if isinstance(statement, TraditionalStatement):
            # Normal no-return-value statement, eg move 10 steps.
            if (
                statement.block_call.opcode in SPECIAL_CASE_OPCODES
            ):  # Hardcode this as a result of the new yield semantics
                statement_list.append(self.generate_yielding_statement_block(statement))
            else:
                statement_list.append(self.generate_block_call(statement.block_call))
            return "\n".join(statement_list)

        elif isinstance(statement, IfStatement):
            statement_list.append(
                f"if {self.generate_expression(statement.condition)} {{"
            )
            statement_list.append(self.generate_stack(statement.body))
            statement_list.append("}")
            return "\n".join(statement_list)

        elif isinstance(statement, IfElseStatement):
            statement_list.append(
                f"if {self.generate_expression(statement.condition)} {{"
            )
            statement_list.append(self.generate_stack(statement.then_body))
            statement_list.append("} else {")
            statement_list.append(self.generate_stack(statement.else_body))
            statement_list.append("}")
            return "\n".join(statement_list)

        elif isinstance(statement, ForeverStatement):
            statement_list.append("for {")
            statement_list.append(self.generate_stack(statement.body))
            statement_list.append(self.generate_quick_yield(warp) + "\n}")
            return "\n".join(statement_list)

        elif isinstance(statement, RepeatStatement):
            statement_list.append(
                f"for i := 0; i < int({self.generate_expression(statement.times)}.NumberValue); i++ {{"
            )
            statement_list.append(self.generate_stack(statement.body))
            statement_list.append(self.generate_quick_yield(warp) + "\n}")
            return "\n".join(statement_list)

        elif isinstance(statement, WaitUntilStatement):
            statement_list.append(
                f"for !{self.generate_expression(statement.condition)} {{ {self.generate_quick_yield(warp=False)} }}"  # Never warp a wait-until block
            )
            return "\n".join(statement_list)

        elif isinstance(statement, RepeatUntilStatement):
            statement_list.append(
                f"for !{self.generate_expression(statement.condition)} {{"
            )
            statement_list.append(self.generate_stack(statement.substack))
            statement_list.append(self.generate_quick_yield(warp) + "\n}")
            return "\n".join(statement_list)

        elif isinstance(statement, ProcedureCall):  # pyright: ignore[reportUnnecessaryIsInstance]
            # Call a custom block
            proc_call = statement.proc_code + "(sprite, control, context, "
            if not statement.inputs is None:
                for input_expression in statement.inputs.values():
                    proc_call += self.generate_expression(input_expression) + ", "
            proc_call += ")"
            statement_list.append(proc_call)
            return "\n".join(statement_list)

        else:
            raise TypeError(
                "Unimplemented statement type: "
                + str(type(statement))
                + " in generate_statement()."
            )  # pyright: ignore[reportUnreachable]

    def generate_custom_blocks(
        self, custom_blocks: list[CustomBlockDeclaration]
    ) -> list[str]:
        """Generate declarations for custom blocks. Automatically take in all possible arguments in case they are needed"""
        functions_list: list[str] = []

        for custom_block in custom_blocks:
            current_function = f"func {custom_block.proc_code}(sprite *{self.scratchISA_prefix}.ScratchSprite, control {self.scratchISA_prefix}.ScratchScriptControl, context *{self.scratchISA_prefix}.Context, "
            for block_input in custom_block.inputs:
                # argname scratch.ScratchValue,
                current_function += block_input.name + (
                    f" {self.scratchISA_prefix}.ScratchValue, "
                    if block_input.type is ValueType.SCRATCH_VALUE
                    else " bool, "
                )
            current_function += f") /* warp:{custom_block.warp} */ {{"  # Add a comment explaining whether or not it is a warp function
            current_function += self.generate_stack(
                custom_block.body, warp=custom_block.warp
            )
            current_function += "}"
            functions_list.append(current_function)

        return functions_list

    def generate_yielding_statement_block(
        self, statement: Statement, warp: bool = False
    ):
        assert isinstance(statement, TraditionalStatement)  # Must be a regular block
        assert not (statement.block_call.inputs is None)  # Must have inputs
        if statement.block_call.opcode == "control_wait":
            duration = statement.block_call.inputs.get("DURATION")
            assert not (duration is None)  # Must have a duration input
            return f"""{{ //Wait x seconds
                startingTime := rl.GetTime()
                for startingTime+{self.generate_expression(duration)}.NumberValue > rl.GetTime() {{
                {self.generate_quick_yield(warp)}
                }}
            }}"""
        elif statement.block_call.opcode == "motion_glideto":
            secs = statement.block_call.inputs.get("SECS")
            to = statement.block_call.inputs.get("TO")
            assert (not (secs is None)) and (
                not (to is None)
            )  # Must have a these inputs
            return f"""{{
            to := {self.generate_expression(to)}
            x := {self.scratchISA_prefix}.ScratchValue{{}}
            y := {self.scratchISA_prefix}.ScratchValue{{}}

            if to.StringValue == "_mouse_" {{
            x = {self.scratchISA_prefix}.Sensing_mousex()
		y = {self.scratchISA_prefix}.Sensing_mousey()
	}}else if to.StringValue == "_random_" {{
		x = {self.scratchISA_prefix}.ValueFromFloat64(float64(-240 + rand.N(240-(-240)+1)))
		y = {self.scratchISA_prefix}.ValueFromFloat64(float64(-180 + rand.N(180-(-180)+1)))
	}} else {{
		x = {self.scratchISA_prefix}.ValueFromFloat64(context.Sprites[to.StringValue].X)
		y = {self.scratchISA_prefix}.ValueFromFloat64(context.Sprites[to.StringValue].Y)
	}}


           	starting_x := sprite.X
	starting_y := sprite.Y
	elapsed_secs := 0.0
	total_secs := {self.generate_expression(secs)}
	for elapsed_secs < total_secs.NumberValue {{
		elapsed_secs = elapsed_secs + float64(rl.GetFrameTime())
		progress := elapsed_secs / total_secs.NumberValue
		sprite.X = starting_x + (x.NumberValue-starting_x)*progress
		sprite.Y = starting_y + (y.NumberValue-starting_y)*progress
		{self.generate_quick_yield(warp)}
	}}

            }}"""

        elif statement.block_call.opcode == "motion_glidesecstoxy":
            secs = statement.block_call.inputs.get("SECS")
            y = statement.block_call.inputs.get("Y")
            x = statement.block_call.inputs.get("X")
            assert (
                (not (secs is None)) and (not (x is None)) and (not (y is None))
            )  # Must have a these inputs
            return f"""{{ //Glide z seconds to x y position
           	starting_x := sprite.X
	starting_y := sprite.Y
	elapsed_secs := 0.0
	total_secs := {self.generate_expression(secs)}
	for elapsed_secs < total_secs.NumberValue {{
		elapsed_secs = elapsed_secs + float64(rl.GetFrameTime())
		progress := elapsed_secs / total_secs.NumberValue
		sprite.X = starting_x + ({self.generate_expression(x)}.NumberValue-starting_x)*progress
		sprite.Y = starting_y + ({self.generate_expression(y)}.NumberValue-starting_y)*progress
		{self.generate_quick_yield(warp)}
	}}
            }}"""

        else:
            raise ValueError(
                f"Should've recieved an acceptable special-case opcode {SPECIAL_CASE_OPCODES}. Got {statement.block_call.opcode}"
            )

    def generate_quick_yield(self, warp: bool) -> str:
        return (
            f"if !{self.scratchISA_prefix}.Yield(control) {{return}}"
            if not warp
            else ""
        )
